package fiber

import (
	"encoding/xml"
	"errors"
	"fmt"
	"reflect"
	"strings"

	"github.com/gofiber/fiber/v2/internal/schema"
	"github.com/gofiber/fiber/v2/utils"
)

// parseJSON parses json body
func parseJSON(body []byte, out interface{}) error {
	// Reset the destination struct if it's a pointer to a struct
	val := reflect.ValueOf(out)
	if val.Kind() == reflect.Ptr && !val.IsNil() {
		elem := val.Elem()
		if elem.Kind() == reflect.Struct && elem.CanSet() {
			elem.Set(reflect.Zero(elem.Type()))
		}
	}
	// We use the default json decoder
	return defaultJSONDecoder(body, out)
}

// defaultJSONDecoder is the default json decoder
var defaultJSONDecoder = func(body []byte, out interface{}) error {
	return utils.UnsafeUnmarshal(body, out)
}
