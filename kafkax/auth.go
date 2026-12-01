// nolint:ireturn,lll,unparam,gosec
package kafkax

import (
	"crypto/tls"
	"crypto/x509"
	"strings"

	"github.com/twmb/franz-go/pkg/sasl"
	"github.com/twmb/franz-go/pkg/sasl/plain"
	"github.com/twmb/franz-go/pkg/sasl/scram"
	"github.com/txix-open/isp-kit/errors"
)

const (
	AuthTypePlain   = "SASL/PLAIN"
	AuthTypeSCRAM   = "SASL/SCRAM"
	AuthTypeNoAuth  = "NO_AUTH"
	ScramTypeSHA256 = "SHA256"
	ScramTypeSHA512 = "SHA512"
)

// Auth holds authentication configuration for connecting to Kafka.
type Auth struct {
	Mechanism *string `validate:"oneof=SASL/PLAIN SASL/SCRAM NO_AUTH" schema:"Механизм аутентификации может принимать значения 'SASL/PLAIN', 'SASL/SCRAM' или 'NO_AUTH' (без аутентификации)"`
	ScramType *string `validate:"oneof=SHA256 SHA512" schema:"Алгоритм используемый в механизме SASL/SCRAM, может принимать значения 'SHA256' или 'SHA512'"`
	Username  string  `schema:"Логин"`
	Password  string  `schemaGen:"sensitive" schema:"Пароль"`
}

// TLS holds TLS configuration for secure connections to Kafka.
type TLS struct {
	RootCA             *string `schema:"Корневой сертификат"`
	PrivateKey         *string `schemaGen:"sensitive" schema:"Закрытый ключ"`
	Certificate        *string `schema:"Сертификат клиента"`
	InsecureSkipVerify bool    `schema:"Пропуск проверки сертификатов"`
}

// PlainAuth creates a SASL/PLAIN authentication mechanism from the provided
// credentials. Returns nil if auth is nil.
func PlainAuth(auth *Auth) sasl.Mechanism {
	if auth == nil {
		return nil
	}

	return plain.Auth{
		User: auth.Username,
		Pass: auth.Password,
	}.AsMechanism()
}

// ScramAuth creates a SASL/SCRAM authentication mechanism from the provided
// credentials. Returns an error if ScramType is not configured or is invalid.
func ScramAuth(auth *Auth) (sasl.Mechanism, error) {
	if auth == nil {
		return nil, nil // nolint:nilnil
	}

	if auth.ScramType == nil {
		return nil, errors.Errorf("scramType is required")
	}

	scramAuth := scram.Auth{
		User: auth.Username,
		Pass: auth.Password,
	}

	switch strings.ToUpper(*auth.ScramType) {
	case ScramTypeSHA256:
		return scramAuth.AsSha256Mechanism(), nil
	case ScramTypeSHA512:
		return scramAuth.AsSha512Mechanism(), nil
	default:
		return nil, errors.Errorf("unexpected scram type %s", *auth.ScramType)
	}
}

// setupSASLMechanism creates the appropriate SASL mechanism based on the
// specified mechanism type and authentication configuration.
func setupSASLMechanism(mechanismType string, auth *Auth) (sasl.Mechanism, error) {
	if auth == nil || mechanismType == AuthTypeNoAuth {
		return nil, nil // nolint:nilnil
	}

	if auth.Username == "" {
		return nil, errors.Errorf("username is required")
	}

	if auth.Password == "" {
		return nil, errors.Errorf("password is required")
	}

	switch mechanismType {
	case AuthTypePlain:
		return PlainAuth(auth), nil
	case AuthTypeSCRAM:
		saslMechanism, err := ScramAuth(auth)
		if err != nil {
			return nil, errors.WithMessage(err, "get scram auth mechanism")
		}
		return saslMechanism, nil
	default:
		return nil, errors.Errorf("unexpected sasl mechanism: %s", mechanismType)
	}
}

// setupTLS creates a TLS configuration from the provided TLS settings. Returns
// nil if cfg is nil.
func setupTLS(cfg *TLS) (*tls.Config, error) {
	if cfg == nil {
		return nil, nil // nolint:nilnil
	}

	if (cfg.Certificate == nil) != (cfg.PrivateKey == nil) {
		return nil, errors.Errorf("either both certificate and key must be set or neither")
	}

	caCertPool := x509.NewCertPool()
	if cfg.RootCA != nil {
		if !caCertPool.AppendCertsFromPEM([]byte(*cfg.RootCA)) {
			return nil, errors.Errorf("failed to parse root ca certificate")
		}
	}

	var certificates []tls.Certificate
	if cfg.Certificate != nil {
		cert, err := tls.X509KeyPair([]byte(*cfg.Certificate), []byte(*cfg.PrivateKey))
		if err != nil {
			return nil, errors.WithMessage(err, "load client certificate")
		}
		certificates = append(certificates, cert)
	}

	return &tls.Config{
		InsecureSkipVerify: cfg.InsecureSkipVerify,
		RootCAs:            caCertPool,
		Certificates:       certificates,
	}, nil
}
