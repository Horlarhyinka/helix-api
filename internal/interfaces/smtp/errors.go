package smtp

import "errors"

var (
	ErrTemplateNotFound     = errors.New("template not found")
	ErrTemplateDataParseErr = errors.New("failed to parse template data")
)
