package sender

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"sync"

	"golang.org/x/sync/singleflight"

	"github.com/aws/aws-sdk-go-v2/aws"
	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/sesv2"
	"github.com/aws/aws-sdk-go-v2/service/sesv2/types"
	"github.com/aws/smithy-go"
	smithyhttp "github.com/aws/smithy-go/transport/http"

	"github.com/flametest/courier/internal/constant/enum"
	"github.com/flametest/courier/internal/infra/model"
	log "github.com/flametest/vita/vlog"
)

const sesDefaultRegion = "us-east-1"

// SesSender sends via AWS SES v2. Clients are cached per
// providerId:version:region so provider edits rotate the client automatically
// and per-send construction cost disappears on the hot path. Construction is
// deduplicated with singleflight: building a client can hit the EC2 metadata
// service (seconds), and a plain mutex would serialize every concurrent send
// behind that network call.
type SesSender struct {
	mu      sync.Mutex
	clients map[string]*sesv2.Client
	sf      singleflight.Group
}

func NewSesSender() *SesSender {
	return &SesSender{clients: map[string]*sesv2.Client{}}
}

func (s *SesSender) ProviderType() string { return string(enum.ProviderTypeSES) }

func (s *SesSender) Send(ctx context.Context, msg Message, provider *model.EmailProvider) (string, error) {
	client, err := s.clientFor(ctx, provider)
	if err != nil {
		return "", err
	}
	input := &sesv2.SendEmailInput{
		FromEmailAddress: aws.String(sesFromAddress(msg.FromName, msg.FromEmail)),
		Destination: &types.Destination{
			ToAddresses:  msg.ToEmails,
			CcAddresses:  msg.CcEmails,
			BccAddresses: msg.BccEmails,
		},
		Content: &types.EmailContent{
			Simple: &types.Message{
				Subject: &types.Content{Data: aws.String(msg.Subject), Charset: aws.String("UTF-8")},
			},
		},
	}
	if msg.ReplyTo != "" {
		input.ReplyToAddresses = []string{msg.ReplyTo}
	}
	if cs := provider.Credentials["configuration_set_name"]; cs != "" {
		input.ConfigurationSetName = aws.String(cs)
	}
	body := &types.Body{}
	switch msg.ContentType {
	case enum.ContentTypeText:
		body.Text = &types.Content{Data: aws.String(msg.Content), Charset: aws.String("UTF-8")}
	default:
		body.Html = &types.Content{Data: aws.String(msg.Content), Charset: aws.String("UTF-8")}
	}
	input.Content.Simple.Body = body

	out, err := client.SendEmail(ctx, input)
	if err != nil {
		return "", classifySesError(err)
	}
	return aws.ToString(out.MessageId), nil
}

func (s *SesSender) clientFor(ctx context.Context, provider *model.EmailProvider) (*sesv2.Client, error) {
	creds := provider.Credentials
	region := creds["region"]
	if region == "" {
		region = sesDefaultRegion
	}
	cacheKey := fmt.Sprintf("%s:%d:%s", provider.Id, uint64(provider.Version.Int64), region)

	// Fast path: cache read only takes the lock for the map lookup.
	s.mu.Lock()
	client, ok := s.clients[cacheKey]
	s.mu.Unlock()
	if ok {
		return client, nil
	}

	// Slow path: concurrent misses for the same key collapse into one build;
	// misses for different keys build in parallel instead of serializing.
	v, err, _ := s.sf.Do(cacheKey, func() (any, error) {
		opts := []func(*awsconfig.LoadOptions) error{awsconfig.WithRegion(region)}
		accessKey, secretKey := creds["access_key_id"], creds["secret_access_key"]
		if accessKey != "" && secretKey != "" {
			opts = append(opts, awsconfig.WithCredentialsProvider(
				credentials.NewStaticCredentialsProvider(accessKey, secretKey, "")))
		}
		// Without static credentials the SDK default chain applies (e.g. the
		// instance IAM role), which is the intended zero-credential setup.
		cfg, err := awsconfig.LoadDefaultConfig(ctx, opts...)
		if err != nil {
			return nil, &RetryableError{Err: fmt.Errorf("load aws config: %w", err)}
		}
		client := sesv2.NewFromConfig(cfg)
		// Bound the cache; provider edits produce new keys and stale entries
		// are harmless, but a hard cap keeps memory flat.
		s.mu.Lock()
		if len(s.clients) > 32 {
			s.clients = map[string]*sesv2.Client{}
		}
		s.clients[cacheKey] = client
		s.mu.Unlock()
		return client, nil
	})
	if err != nil {
		return nil, err
	}
	return v.(*sesv2.Client), nil
}

func sesFromAddress(fromName, fromEmail string) string {
	if fromName == "" {
		return fromEmail
	}
	return fmt.Sprintf("%s <%s>", encodeDisplayName(fromName), fromEmail)
}

// classifySesError maps SES/SDK failures onto the retryable/permanent split:
// throttling, 5xx and transport errors stay retryable, rejections do not.
func classifySesError(err error) error {
	var respErr *smithyhttp.ResponseError
	if errors.As(err, &respErr) && respErr.Response != nil {
		if status := respErr.Response.StatusCode; status == http.StatusTooManyRequests || status >= 500 {
			return &RetryableError{Err: fmt.Errorf("ses http %d: %w", status, err)}
		}
		return err
	}
	var apiErr smithy.APIError
	if errors.As(err, &apiErr) {
		switch apiErr.ErrorCode() {
		case "Throttling", "ThrottlingException", "TooManyRequestsException",
			"LimitExceededException", "DailyQuotaExceededException", "SendingPausedException":
			return &RetryableError{Err: err}
		}
		return err
	}
	var netErr net.Error
	if errors.As(err, &netErr) {
		return &RetryableError{Err: err}
	}
	var opErr *smithy.OperationError
	if errors.As(err, &opErr) {
		return &RetryableError{Err: err}
	}
	log.Warn().Any("error", err.Error()).Msg("ses send: unclassified error treated as permanent")
	return err
}
