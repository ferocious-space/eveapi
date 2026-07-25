package yamlparser

import (
	"reflect"
	"strconv"
	"strings"
	"time"

	. "github.com/dave/jennifer/jen"
	"github.com/go-openapi/inflect"
)

// uniqueName keeps a generated type name from colliding with one already
// claimed by another file in the same package. Every generated file shares
// package sde, but each is produced independently, so a nested type derived
// from a field name (SkinrSlot + Name) can land on a name another file uses for
// its top-level element (skinrSlotNames.yaml -> SkinrSlotName).
func uniqueName(name string, reserved map[string]bool) string {
	if !reserved[name] {
		return name
	}
	for i := 2; ; i++ {
		candidate := name + strconv.Itoa(i)
		if !reserved[candidate] {
			return candidate
		}
	}
}

func jenGenerator(in reflect.Type, typeName string, depth int, reserved map[string]bool) (*Statement, map[string]*Statement) {
	extra := make(map[string]*Statement)
	ref := in
	t := Empty()
	switch ref.Kind() {
	case reflect.Ptr:
		elem, x := jenGenerator(ref.Elem(), typeName, depth+1, reserved)
		for k, v := range x {
			extra[k] = v
		}
		t.Add(Op("*").Add(elem))
	case reflect.Map:
		field := ref.Elem()
		isEmpty := false
		isStruct := false
		isPtr := false
		isTimeStruct := false
		if field.Kind() == reflect.Ptr {
			isPtr = true
			field = field.Elem()
		}
		if field.Kind() == reflect.Struct {
			isStruct = true
			if field.NumField() == 0 {
				isEmpty = true
			}
		}

		if field == reflect.TypeOf(time.Time{}) {
			isTimeStruct = true
		}

		key, _ := jenGenerator(ref.Key(), typeName, depth+1, reserved)
		if isStruct {
			if isEmpty {
				t.Add(Map(key).Struct())
			} else {
				if isTimeStruct {
					t.Add(Map(key).Qual("time", "Time"))
				} else {
					singularName := inflect.Singularize(typeName)
					if depth > 0 {
						singularName = typeName
					}
					elem, x := jenGenerator(field, singularName, depth+1, reserved)
					for k, v := range x {
						extra[k] = v
					}
					if isPtr {
						t.Add(Map(key).Op("*").Id(singularName))
					} else {
						t.Add(Map(key).Id(singularName))
					}
					extra[singularName] = elem
				}
			}
		} else {
			elem, x := jenGenerator(field, typeName, depth+1, reserved)
			for k, v := range x {
				extra[k] = v
			}
			t.Add(Map(key).Add(elem))
		}
	case reflect.Slice:
		field := ref.Elem()
		isStruct := false
		isPtr := false
		isEmpty := false
		isTimeStruct := false
		if field.Kind() == reflect.Ptr {
			isPtr = true
			field = field.Elem()
		}
		if field.Kind() == reflect.Struct {
			isStruct = true
			if field.NumField() == 0 {
				isEmpty = true
			}
		}

		if field == reflect.TypeOf(time.Time{}) {
			isTimeStruct = true
		}

		singularName := inflect.Singularize(typeName)
		if depth > 0 {
			singularName = typeName
		}
		elem, x := jenGenerator(field, singularName, depth+1, reserved)
		for k, v := range x {
			extra[k] = v
		}
		if isStruct {
			if isEmpty {
				//t.Index().Struct()
				if isPtr {
					t.Index().Op("*").Id(singularName)
				} else {
					t.Index().Id(singularName)
				}
				extra[singularName] = elem
			} else {
				if isTimeStruct {
					t.Qual("time", "Time")
				} else {
					if isPtr {
						t.Index().Op("*").Id(singularName)
					} else {
						t.Index().Id(singularName)
					}
					extra[singularName] = elem
				}
			}
		} else {
			t.Index().Add(elem)
		}
	case reflect.String:
		t.Add(String())
	case reflect.Bool:
		t.Add(Bool())
	case reflect.Float64:
		t.Add(Float64())
	case reflect.Int32:
		t.Add(Int32())
	case reflect.Int64:
		t.Add(Int64())
	case reflect.Int:
		t.Add(Int())
	case reflect.Uint8:
		t.Add(Uint8())
	case reflect.Uint64:
		t.Add(Uint64())
	case reflect.Uint:
		t.Add(Uint())
	case reflect.Struct:
		fields := make([]Code, 0)
		if ref.NumField() == 0 {
			t.Add(Struct())
		} else {
			for i := 0; i < ref.NumField(); i++ {
				field := ref.Field(i)
				fieldName := field.Name
				singularName := inflect.Singularize(typeName) + fieldName

				if strings.HasSuffix(fieldName, "ID") {
					singularName = inflect.Singularize(typeName) + inflect.Singularize(fieldName)
				}

				if depth > 1 {
					singularName = typeName + fieldName
					if strings.HasSuffix(fieldName, "ID") {
						singularName = typeName + inflect.Singularize(fieldName)
					}
				}
				singularName = uniqueName(singularName, reserved)

				isEmpty := false
				isStruct := false
				isPtr := false
				isTimeStruct := false

				if field.Type.Kind() == reflect.Ptr {
					isPtr = true
					field.Type = field.Type.Elem()
				}

				if field.Type == reflect.TypeOf(time.Time{}) {
					isTimeStruct = true
				}

				if field.Type.Kind() == reflect.Struct {
					isStruct = true
					if field.Type.NumField() == 0 {
						isEmpty = true
					}
				}

				content := field.Tag.Get("yaml")

				tags := map[string]string{
					"yaml": content,
					"json": content,
					"bson": content,
					"db":   content,
				}

				elem, x := jenGenerator(field.Type, singularName, depth+1, reserved)
				for k, v := range x {
					extra[k] = v
				}

				if isStruct {
					if isEmpty {
						//fields = append(fields, Id(fieldName).Add(Struct()).Tag(tags))
						if isPtr {
							fields = append(fields, Id(fieldName).Op("*").Id(singularName).Tag(tags))
						} else {
							fields = append(fields, Id(fieldName).Id(singularName).Tag(tags))
						}
						extra[singularName] = Empty().Add(elem)
					} else {
						if isTimeStruct {
							fields = append(fields, Id(fieldName).Add(Qual("time", "Time")).Tag(tags))
							extra = map[string]*Statement{}
						} else {
							if isPtr {
								fields = append(fields, Id(fieldName).Op("*").Id(singularName).Tag(tags))
							} else {
								fields = append(fields, Id(fieldName).Id(singularName).Tag(tags))
							}
							extra[singularName] = Empty().Add(elem)
						}
					}
				} else {
					if isPtr {
						fields = append(fields, Id(fieldName).Op("*").Add(elem).Tag(tags))
					} else {
						fields = append(fields, Id(fieldName).Add(elem).Tag(tags))
					}
				}
			}
			t.Add(Struct(fields...))
		}
	}
	return t, extra
}
