package namecheap

import (
	"fmt"
	"net/url"
	"reflect"
	"strconv"
	"strings"
)

func structToValues(input interface{}) (url.Values, error) {
	values := url.Values{}

	v := reflect.ValueOf(input)
	if v.Kind() == reflect.Ptr {
		v = v.Elem()
	}

	if v.Kind() != reflect.Struct {
		return nil, fmt.Errorf("structToValues: expected struct")
	}

	t := v.Type()

	for i := 0; i < v.NumField(); i++ {
		fieldValue := v.Field(i)
		fieldType := t.Field(i)

		tag := fieldType.Tag.Get("url")
		if tag == "" {
			continue
		}

		tag = strings.Split(tag, ",")[0]

		// Skip zero values
		if fieldValue.IsZero() {
			continue
		}

		switch fieldValue.Kind() {
		case reflect.String:
			values.Set(tag, fieldValue.String())

		case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
			values.Set(tag, strconv.FormatInt(fieldValue.Int(), 10))

		case reflect.Bool:
			values.Set(tag, strconv.FormatBool(fieldValue.Bool()))

		default:
			return nil, fmt.Errorf("unsupported field type: %s", fieldValue.Kind())
		}
	}

	return values, nil
}
