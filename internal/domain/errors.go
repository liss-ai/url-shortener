package domain

import "errors"

var ErrLinkNotFound = errors.New("link not found")
var ErrShortCodeGenerationFailed = errors.New("failed to generate unique short code")
var ErrEmptyURL = errors.New("url is required")
var ErrInvalidURL = errors.New("invalid url")
var ErrEmptyShortCode = errors.New("short code is required")
var ErrInvalidShortCode = errors.New("invalid short code")
var ErrShortCodeConflict = errors.New("short code already exists")
var ErrOriginalURLConflict = errors.New("original url already exists")
