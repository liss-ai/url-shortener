package domain

import "errors"

var ErrLinkNotFound = errors.New("link not found")
var ErrShortCodeGenerationFailed = errors.New("failed to generate unique short code")
var ErrEmptyURL = errors.New("url is required")
var ErrInvalidURL = errors.New("invalid url")
