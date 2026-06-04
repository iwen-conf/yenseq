package aiquery

import "errors"

var (
	ErrLLMNotConfigured      = errors.New("LLM_NOT_CONFIGURED")
	ErrQuestionRequired      = errors.New("QUESTION_REQUIRED")
	ErrUnsupportedQuery      = errors.New("UNSUPPORTED_QUERY")
	ErrUnsafeSQL             = errors.New("UNSAFE_SQL")
	ErrMultiTableUnsupported = errors.New("MULTI_TABLE_UNSUPPORTED")
)
