package utils

import (
	"fmt"
	"reflect"
)

func MergeNonNilFields(dst, src interface{}) error {
	if dst == nil || src == nil {
		return fmt.Errorf("dst or src is nil")
	}
	vDst := reflect.ValueOf(dst)
	vSrc := reflect.ValueOf(src)

	if vDst.Kind() != reflect.Ptr {
		return fmt.Errorf("dst must be a pointer to a struct")
	}
	if vSrc.Kind() != reflect.Ptr {
		return fmt.Errorf("src must be a pointer to a struct")
	}

	vDstElem := vDst.Elem()
	vSrcElem := vSrc.Elem()
	if vDstElem.Kind() != reflect.Struct || vSrcElem.Kind() != reflect.Struct {
		return fmt.Errorf("dst and src must point to struct")
	}

	tSrc := vSrcElem.Type()
	for i := 0; i < vSrcElem.NumField(); i++ {
		srcFieldVal := vSrcElem.Field(i)
		srcFieldType := tSrc.Field(i)
		fieldName := srcFieldType.Name

		if !srcFieldVal.CanInterface() {
			continue
		}
		if srcFieldVal.Kind() != reflect.Ptr || srcFieldVal.IsNil() {
			continue
		}

		dstFieldVal := vDstElem.FieldByName(fieldName)
		if !dstFieldVal.IsValid() {
			continue
		}
		if !dstFieldVal.CanSet() {
			continue
		}
		srcElemVal := srcFieldVal.Elem()
		if srcElemVal.Type().AssignableTo(dstFieldVal.Type()) {
			dstFieldVal.Set(srcElemVal)
		} else if srcElemVal.Type().ConvertibleTo(dstFieldVal.Type()) {
			dstFieldVal.Set(srcElemVal.Convert(dstFieldVal.Type()))
		} else {
			return fmt.Errorf("cannot assign field %s : src type %s is not assignable/convertible to dst type %s",
				fieldName, srcElemVal.Type().String(), dstFieldVal.Type().String())
		}
	}
	return nil
}
