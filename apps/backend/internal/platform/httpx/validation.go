package httpx

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"mime"
	"mini-erp/backend/internal/platform/response"
	"net/http"
	"reflect"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
)

func (a Handler) Bind(c *gin.Context, in any) bool {
	content, _, err := mime.ParseMediaType(c.GetHeader("Content-Type"))
	if err != nil || content != "application/json" {
		response.Error(c, 415, "Gunakan Content-Type application/json", nil)
		return false
	}
	decoder := json.NewDecoder(c.Request.Body)
	var raw json.RawMessage
	err = decoder.Decode(&raw)
	if err == nil {
		if len(bytes.TrimSpace(raw)) == 0 || bytes.TrimSpace(raw)[0] != '{' {
			err = errors.New("body must be object")
		} else {
			strict := json.NewDecoder(bytes.NewReader(raw))
			strict.DisallowUnknownFields()
			err = strict.Decode(in)
		}
	}
	if err == nil {
		var extra any
		if e := decoder.Decode(&extra); e != io.EOF {
			if e != nil {
				err = e
			} else {
				err = errors.New("multiple JSON values")
			}
		}
	}
	if err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			response.Error(c, 413, "Body maksimal 1 MiB", nil)
		} else {
			response.Error(c, 400, "JSON tidak valid atau mengandung field tidak dikenal", nil)
		}
		return false
	}
	// null is not an object, even if all properties of a PATCH are optional.
	if reflect.ValueOf(in).Kind() != reflect.Pointer {
		response.Error(c, 400, "Body harus objek JSON", nil)
		return false
	}
	trimInput(reflect.ValueOf(in), "")
	if err = a.Validate.Struct(in); err != nil {
		details := map[string][]string{}
		var fields validator.ValidationErrors
		if errors.As(err, &fields) {
			for _, field := range fields {
				details[field.Field()] = append(details[field.Field()], "Tidak memenuhi aturan "+field.Tag())
			}
		}
		response.Error(c, 422, "Input tidak memenuhi validasi", details)
		return false
	}
	return true
}

func ValidatorEngine() *validator.Validate {
	v := validator.New()
	v.RegisterTagNameFunc(func(field reflect.StructField) string {
		name := strings.SplitN(field.Tag.Get("json"), ",", 2)[0]
		if name == "-" {
			return ""
		}
		if name == "" {
			return field.Name
		}
		return name
	})
	return v
}

func trimInput(v reflect.Value, name string) {
	if v.Kind() == reflect.Pointer {
		if !v.IsNil() {
			trimInput(v.Elem(), name)
		}
		return
	}
	switch v.Kind() {
	case reflect.Struct:
		for i := 0; i < v.NumField(); i++ {
			field := v.Type().Field(i)
			trimInput(v.Field(i), field.Tag.Get("json"))
		}
	case reflect.String:
		if v.CanSet() && !strings.Contains(name, "password") {
			v.SetString(strings.TrimSpace(v.String()))
		}
	}
}
