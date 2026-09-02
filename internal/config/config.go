package config

import (
	"errors"
	"fmt"
	"time"

	"github.com/flametest/vita/vgorm"
	log "github.com/flametest/vita/vlog"
	"github.com/flametest/vita/vserver"
	"github.com/spf13/viper"
)

type Config struct {
	AppConfig  vserver.EchoServerConfig `json:"app_config" yaml:"AppConfig"`
	LogLevel   log.Level                `json:"log_level" yaml:"LogLevel"`
	Datasource *vgorm.Config            `json:"datasource" yaml:"Datasource"`
	Taskd      *TaskdConfig             `json:"taskd" yaml:"Taskd"`
	Email      *EmailConfig             `json:"email" yaml:"Email"`
}

// TaskdConfig points courier at the taskd instance used for async delivery.
// CallbackBaseURL must be reachable *from taskd*; it is where taskd POSTs the
// execute callback for every registered email task. CallbackToken, when set,
// is carried inside the task params and verified on the callback, so random
// internal callers cannot trigger deliveries by guessing a log id (empty =
// check disabled, e.g. for local development).
type TaskdConfig struct {
	BaseURL         string `json:"base_url" yaml:"BaseURL"`
	CallbackBaseURL string `json:"callback_base_url" yaml:"CallbackBaseURL"`
	TaskName        string `json:"task_name" yaml:"TaskName"`
	MaxRetries      int    `json:"max_retries" yaml:"MaxRetries"`
	CallbackToken   string `json:"callback_token" yaml:"CallbackToken"`
}

// EmailConfig tunes the sending pipeline. Zero values are filled in by
// ResolveEmailConfig, so the config section itself is optional.
type EmailConfig struct {
	Async            bool          `json:"async" yaml:"Async"`
	SweepInterval    time.Duration `json:"sweep_interval" yaml:"SweepInterval"`
	SweepGracePeriod time.Duration `json:"sweep_grace_period" yaml:"SweepGracePeriod"`
	SweepBatchSize   int           `json:"sweep_batch_size" yaml:"SweepBatchSize"`
	// DeadLetterAfter bounds how long a row may sit in init before the
	// sweeper's dead-letter pass gives up on it (status -> fail,
	// error_code -> retry_exhausted). It must comfortably exceed taskd's
	// full retry schedule (backoff base * 2^max_retries, capped).
	DeadLetterAfter time.Duration `json:"dead_letter_after" yaml:"DeadLetterAfter"`
}

func ParseConfig(path string) (*Config, error) {
	cfg := &Config{}
	v := viper.New()
	v.SetConfigFile(path)
	v.SetConfigType("yaml")
	if err := v.ReadInConfig(); err != nil {
		return nil, err
	}
	if err := v.Unmarshal(cfg); err != nil {
		return nil, err
	}
	if err := cfg.validate(); err != nil {
		return nil, fmt.Errorf("invalid config: %w", err)
	}
	return cfg, nil
}

func (c *Config) validate() error {
	if c.AppConfig.Name == "" {
		return errors.New("app_config.name is required")
	}
	if c.AppConfig.Addr == "" {
		return errors.New("app_config.addr is required")
	}
	if c.Datasource == nil {
		return errors.New("datasource is required")
	}
	switch c.Datasource.Dialect {
	case vgorm.DialectPostgres, vgorm.DialectMySQL, vgorm.DialectSQLite3:
	default:
		return fmt.Errorf("datasource.dialect %q is not supported (use postgres, mysql, or sqlite3)", c.Datasource.Dialect)
	}
	if c.Datasource.Database == "" {
		return errors.New("datasource.database is required")
	}
	if c.Datasource.Dialect != vgorm.DialectSQLite3 {
		if c.Datasource.Host == "" {
			return errors.New("datasource.host is required for postgres/mysql")
		}
		if c.Datasource.Port == "" {
			return errors.New("datasource.port is required for postgres/mysql")
		}
	}
	// Async sending (the default) needs a taskd to register tasks with.
	if c.Email == nil || c.Email.Async {
		if c.Taskd == nil {
			return errors.New("taskd is required for async sending (or set email.async=false)")
		}
		if c.Taskd.BaseURL == "" {
			return errors.New("taskd.base_url is required")
		}
		if c.Taskd.CallbackBaseURL == "" {
			return errors.New("taskd.callback_base_url is required")
		}
	}
	return nil
}

// ResolveTaskdConfig fills defaults for optional taskd fields. The section is
// optional in sync mode (email.async=false), where the client is built but
// never used.
func (c *Config) ResolveTaskdConfig() TaskdConfig {
	resolved := TaskdConfig{}
	if c.Taskd != nil {
		resolved = TaskdConfig{
			BaseURL:         c.Taskd.BaseURL,
			CallbackBaseURL: c.Taskd.CallbackBaseURL,
			TaskName:        c.Taskd.TaskName,
			MaxRetries:      c.Taskd.MaxRetries,
			CallbackToken:   c.Taskd.CallbackToken,
		}
	}
	if resolved.TaskName == "" {
		resolved.TaskName = "courier-email"
	}
	if resolved.MaxRetries <= 0 {
		resolved.MaxRetries = 5
	}
	return resolved
}

// ResolveEmailConfig fills defaults for optional email fields. Async defaults
// to true: when the Taskd section exists the service runs the outbox pipeline.
func (c *Config) ResolveEmailConfig() EmailConfig {
	email := EmailConfig{Async: true}
	if c.Email != nil {
		email = *c.Email
	}
	if email.SweepInterval <= 0 {
		email.SweepInterval = 60 * time.Second
	}
	if email.SweepGracePeriod <= 0 {
		email.SweepGracePeriod = 120 * time.Second
	}
	if email.SweepBatchSize <= 0 {
		email.SweepBatchSize = 200
	}
	if email.DeadLetterAfter <= 0 {
		email.DeadLetterAfter = 24 * time.Hour
	}
	return email
}
