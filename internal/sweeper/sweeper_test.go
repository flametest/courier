package sweeper

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"sync"
	"testing"
	"time"

	"github.com/flametest/courier/internal/config"
	"github.com/flametest/courier/internal/constant/enum"
	"github.com/flametest/courier/internal/infra/model"
	"github.com/flametest/courier/internal/infra/repository"
	"github.com/flametest/courier/internal/service/taskd"
	"github.com/flametest/vita/verrors"
	"github.com/flametest/vita/vgorm"
	log "github.com/flametest/vita/vlog"
)

// vlog is process-global and nil until initialized; the sweeper logs on its
// hot paths, so tests must install a logger first.
func TestMain(m *testing.M) {
	log.InitLogger(log.ZerologType, "sweeper-test", log.ErrorLevel)
	os.Exit(m.Run())
}

// fakeLogRepo implements just the methods the sweeper touches; everything
// else panics so an unexpected call fails the test loudly.
type fakeLogRepo struct {
	mu         sync.Mutex
	rows       []*model.EmailLog
	setTaskIDs map[string]string
	markFailed map[string]string // logID -> error code
	listErr    error
}

func (f *fakeLogRepo) list(filterFn func(*model.EmailLog) bool, limit int) []*model.EmailLog {
	f.mu.Lock()
	defer f.mu.Unlock()
	var out []*model.EmailLog
	for _, r := range f.rows {
		if filterFn(r) {
			out = append(out, r)
			if len(out) == limit {
				break
			}
		}
	}
	return out
}

func (f *fakeLogRepo) ListSweepCandidates(_ context.Context, cutoff time.Time, limit int) ([]*model.EmailLog, error) {
	if f.listErr != nil {
		return nil, f.listErr
	}
	return f.list(func(r *model.EmailLog) bool {
		return r.Status == enum.EmailLogStatusInit && r.TaskID == "" && r.CreatedAt.Before(cutoff)
	}, limit), nil
}

func (f *fakeLogRepo) ListStaleInitRows(_ context.Context, cutoff time.Time, limit int) ([]*model.EmailLog, error) {
	if f.listErr != nil {
		return nil, f.listErr
	}
	return f.list(func(r *model.EmailLog) bool {
		return r.Status == enum.EmailLogStatusInit && r.CreatedAt.Before(cutoff)
	}, limit), nil
}

func (f *fakeLogRepo) SetTaskID(_ context.Context, id, taskID string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.setTaskIDs == nil {
		f.setTaskIDs = map[string]string{}
	}
	f.setTaskIDs[id] = taskID
	return nil
}

func (f *fakeLogRepo) MarkFailed(_ context.Context, id, errorCode, _ string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, r := range f.rows {
		if r.Id == id && r.Status == enum.EmailLogStatusInit {
			r.Status = enum.EmailLogStatusFail
			r.ErrorCode = errorCode
			if f.markFailed == nil {
				f.markFailed = map[string]string{}
			}
			f.markFailed[id] = errorCode
			return nil
		}
	}
	return verrors.ConflictError("not in init state")
}

func (f *fakeLogRepo) unaffected(string) { panic("not used by sweeper tests") }

// Stubs to satisfy the interface; panics keep them honest.
func (f *fakeLogRepo) Create(context.Context, *model.EmailLog) error { panic("unused") }
func (f *fakeLogRepo) GetById(context.Context, string) (*model.EmailLog, error) {
	panic("unused")
}
func (f *fakeLogRepo) List(context.Context, repository.EmailLogFilter, int, int) ([]*model.EmailLog, error) {
	panic("unused")
}
func (f *fakeLogRepo) Count(context.Context, repository.EmailLogFilter) (int64, error) {
	panic("unused")
}
func (f *fakeLogRepo) MarkSuccess(context.Context, string, string) error { panic("unused") }
func (f *fakeLogRepo) RecordTransientError(context.Context, string, string, string) error {
	panic("unused")
}
func (f *fakeLogRepo) RecordFailedAttempt(context.Context, string, string, string) error {
	panic("unused")
}
func (f *fakeLogRepo) CountRecipientsInWindow(context.Context, string, time.Time, string) (int64, error) {
	panic("unused")
}

// fakeTaskd is an httptest server speaking the subset of taskd's API the
// sweeper uses: create task + search by ref_id.
type fakeTaskd struct {
	mu       sync.Mutex
	refIDs   map[string]bool // registered ref_ids
	nextID   int
	failNext bool
	srv      *httptest.Server
}

func newFakeTaskd() *fakeTaskd {
	ft := &fakeTaskd{refIDs: map[string]bool{}}
	mux := http.NewServeMux()
	mux.HandleFunc("POST /v1/tasks", func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			RefID string `json:"ref_id"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		ft.mu.Lock()
		defer ft.mu.Unlock()
		if ft.refIDs[body.RefID] || ft.failNext {
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte(`{"message":"duplicate ref_id"}`))
			return
		}
		ft.refIDs[body.RefID] = true
		ft.nextID++
		w.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(w).Encode(map[string]any{"id": fmt.Sprintf("task-%d", ft.nextID), "ref_id": body.RefID})
	})
	mux.HandleFunc("GET /v1/tasks", func(w http.ResponseWriter, r *http.Request) {
		refID := r.URL.Query().Get("search")
		ft.mu.Lock()
		defer ft.mu.Unlock()
		tasks := []map[string]any{}
		if ft.refIDs[refID] {
			tasks = append(tasks, map[string]any{"id": "task-found", "ref_id": refID})
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"tasks": tasks})
	})
	ft.srv = httptest.NewServer(mux)
	return ft
}

func (f *fakeTaskd) client() *taskd.Client {
	return taskd.NewClient(config.TaskdConfig{
		BaseURL: f.srv.URL, CallbackBaseURL: "http://courier.invalid",
	})
}

func TestSweeperReRegistersOrphans(t *testing.T) {
	ft := newFakeTaskd()
	defer ft.srv.Close()
	old := time.Now().Add(-10 * time.Minute)
	repo := &fakeLogRepo{rows: []*model.EmailLog{
		{BasePostgres: withTime("log-1", old), Status: enum.EmailLogStatusInit, TaskID: ""},
		{BasePostgres: withTime("log-2", old), Status: enum.EmailLogStatusInit, TaskID: "already"},
		{BasePostgres: withTime("log-3", old), Status: enum.EmailLogStatusSuccess, TaskID: ""},
	}}
	s := New(config.EmailConfig{
		SweepInterval: time.Hour, SweepGracePeriod: time.Minute,
		SweepBatchSize: 10, DeadLetterAfter: 24 * time.Hour,
	}, repo, ft.client())

	s.reRegister(context.Background())

	if got := repo.setTaskIDs["log-1"]; got == "" {
		t.Fatal("orphan log-1 was not re-registered")
	}
	if _, ok := repo.setTaskIDs["log-2"]; ok {
		t.Error("row that already has a task must not be re-registered")
	}
	if _, ok := repo.setTaskIDs["log-3"]; ok {
		t.Error("terminal row must not be re-registered")
	}
}

// When taskd already has the task (register succeeded but the response was
// lost), the sweeper must recover the task id via the ref_id lookup instead
// of leaving the row orphaned forever.
func TestSweeperRecoversTaskIDByRefID(t *testing.T) {
	ft := newFakeTaskd()
	defer ft.srv.Close()
	ft.mu.Lock()
	ft.refIDs["email:log-x"] = true // taskd already knows this one
	ft.mu.Unlock()
	repo := &fakeLogRepo{rows: []*model.EmailLog{
		{BasePostgres: withTime("log-x", time.Now().Add(-10*time.Minute)), Status: enum.EmailLogStatusInit, TaskID: ""},
	}}
	s := New(config.EmailConfig{
		SweepInterval: time.Hour, SweepGracePeriod: time.Minute,
		SweepBatchSize: 10, DeadLetterAfter: 24 * time.Hour,
	}, repo, ft.client())

	s.reRegister(context.Background())

	if got := repo.setTaskIDs["log-x"]; got != "task-found" {
		t.Fatalf("expected recovered task id task-found, got %q", got)
	}
}

func TestSweeperDeadLettersStaleInitRows(t *testing.T) {
	ft := newFakeTaskd()
	defer ft.srv.Close()
	ancient := time.Now().Add(-48 * time.Hour)
	recent := time.Now().Add(-5 * time.Minute)
	repo := &fakeLogRepo{rows: []*model.EmailLog{
		{BasePostgres: withTime("stale", ancient), Status: enum.EmailLogStatusInit, TaskID: "task-9"},
		{BasePostgres: withTime("fresh", recent), Status: enum.EmailLogStatusInit, TaskID: ""},
		{BasePostgres: withTime("done", ancient), Status: enum.EmailLogStatusSuccess},
	}}
	s := New(config.EmailConfig{
		SweepInterval: time.Hour, SweepGracePeriod: time.Minute,
		SweepBatchSize: 10, DeadLetterAfter: 24 * time.Hour,
	}, repo, ft.client())

	s.deadLetter(context.Background())

	if code := repo.markFailed["stale"]; code != enum.ErrCodeRetryExhausted {
		t.Errorf("stale init row must be dead-lettered with retry_exhausted, got %q", code)
	}
	if _, ok := repo.markFailed["fresh"]; ok {
		t.Error("row inside DeadLetterAfter must be left alone")
	}
	if _, ok := repo.markFailed["done"]; ok {
		t.Error("terminal rows must not be dead-lettered")
	}
}

func TestSweeperDeadLetterListErrorIsSwallowed(t *testing.T) {
	ft := newFakeTaskd()
	defer ft.srv.Close()
	repo := &fakeLogRepo{listErr: errors.New("db down")}
	s := New(config.EmailConfig{
		SweepInterval: time.Hour, SweepGracePeriod: time.Minute,
		SweepBatchSize: 10, DeadLetterAfter: 24 * time.Hour,
	}, repo, ft.client())
	// Must not panic; the tick just logs and moves on.
	s.deadLetter(context.Background())
	s.reRegister(context.Background())
}

func withTime(id string, createdAt time.Time) vgorm.BasePostgres {
	return vgorm.BasePostgres{Id: id, CreatedAt: createdAt}
}
