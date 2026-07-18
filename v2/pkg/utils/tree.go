package utils

import "reflect"

func MapTree[T any, U any](node *T, childFieldName string, mapper func(*T) *U) *U {
	if node == nil {
		return nil
	}

	mapped := mapper(node)

	nodeVal := reflect.ValueOf(node).Elem()
	mappedVal := reflect.ValueOf(mapped).Elem()

	childField := nodeVal.FieldByName(childFieldName)
	if childField.IsValid() && childField.Kind() == reflect.Slice {
		length := childField.Len()
		if length > 0 {
			newChildren := reflect.MakeSlice(
				mappedVal.FieldByName(childFieldName).Type(),
				length,
				length,
			)

			for i := 0; i < length; i++ {
				child := childField.Index(i).Interface()
				mappedChild := MapTree(child.(*T), childFieldName, mapper)
				newChildren.Index(i).Set(reflect.ValueOf(mappedChild))
			}

			mappedVal.FieldByName(childFieldName).Set(newChildren)
		}
	}

	return mapped
}
