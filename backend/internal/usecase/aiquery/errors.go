package aiquery

import "errors"

var (
	ErrLLMNotConfigured      = errors.New("LLM_NOT_CONFIGURED")
	ErrLLMTimeout            = errors.New("LLM_TIMEOUT")
	ErrQuestionRequired      = errors.New("QUESTION_REQUIRED")
	ErrUnsupportedQuery      = errors.New("UNSUPPORTED_QUERY")
	ErrUnsafeSQL             = errors.New("UNSAFE_SQL")
	ErrSensitiveOperation    = errors.New("SENSITIVE_OPERATION")
	ErrMultiTableUnsupported = errors.New("MULTI_TABLE_UNSUPPORTED")
)
