package apperror

import "errors"

var ErrConflict = errors.New("status tidak sesuai atau transaksi sudah diproses")
var ErrInvalid = errors.New("data tidak valid")
