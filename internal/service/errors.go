package service

import "errors"

var (
	ErrPriceProviderDown = errors.New("price provider down")
	ErrInvalidInput      = errors.New("invalid input")
)
