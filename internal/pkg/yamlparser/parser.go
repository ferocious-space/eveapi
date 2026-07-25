package yamlparser

import (
	"bufio"
	"fmt"
	"os"
	"reflect"

	"github.com/go-openapi/inflect"
	"github.com/goccy/go-json"
	"gopkg.in/yaml.v3"
)

func dumpObj(i interface{}) {
	bin, _ := json.MarshalIndent(i, "", " ")
	fmt.Println(string(bin))
}

func RawUnmarshaler(path string) (yaml.Node, error) {
	var out yaml.Node
	dataFile, err := os.Open(path)
	if err != nil {
		return yaml.Node{}, err
	}
	decoder := yaml.NewDecoder(bufio.NewReader(dataFile))
	if err := decoder.Decode(&out); err != nil {
		return yaml.Node{}, err
	}
	return out, nil
}

func NameForType(typeName string) (singularName string, pluralName string) {
	singularName = inflect.Singularize(typeName)
	pluralName = inflect.Pluralize(singularName)
	return
}

func ParseString(yamlString string) (reflect.Type, error) {
	ntf := yaml.Node{}
	if err := yaml.Unmarshal([]byte(yamlString), &ntf); err != nil {
		return nil, err
	}
	return ParseYAML(&ntf)
}

func YamlString(yamlString string) (*yaml.Node, error) {
	var obj yaml.Node
	if err := yaml.Unmarshal([]byte(yamlString), &obj); err != nil {
		return nil, err
	}
	return &obj, nil
}

func ParseYAML(node *yaml.Node) (reflect.Type, error) {
	return nodeWalk(node, 0, nil, ""), nil
}

func ParseFile(yamlPath string) (reflect.Type, error) {
	data, err := RawUnmarshaler(yamlPath)
	if err != nil {
		return nil, err
	}
	return nodeWalk(&data, 0, nil, ""), nil
}

func DeepMergeList(types []reflect.Type) reflect.Type {
	if len(types) > 0 {
		if len(types) == 1 {
			return types[0]
		}
		first := types[0]
		rest := types[1:]
		for _, t := range rest {
			first = deepMerge(first, t)
		}
		return first
	}
	return nil
}

func deepMerge(src reflect.Type, dst reflect.Type) reflect.Type {
	if src == nil {
		if dst == nil {
			return typeEmpty()
		}
		return dst
	}
	if dst == nil {
		return src
	}
	if src == dst {
		return src
	}

	// handle empty
	if isTypeEmpty(src) {
		if isTypeEmpty(dst) {
			return typeEmpty()
		}
		return dst
	} else {
		if isTypeEmpty(dst) {
			return src
		}
	}

	isPtr := false
	stype := src.String()
	dtype := dst.String()
	_, _ = stype, dtype
	var source, dest reflect.Type
	source = src
	if src.Kind() == reflect.Ptr {
		isPtr = true
		source = src.Elem()
	}
	dest = dst
	if dst.Kind() == reflect.Ptr {
		isPtr = true
		dest = dst.Elem()
	}

	// they are the same type
	if source == dest {
		return src
	}
	// they are same kind
	if source.Kind() == dest.Kind() {
		switch source.Kind() {
		case reflect.Struct:
			var mergeFields []reflect.StructField
			for i := 0; i < source.NumField(); i++ {
				mergeFields = append(mergeFields, source.Field(i))
			}
			for i := 0; i < dest.NumField(); i++ {
				sField := dest.Field(i)
				if isTypeEmpty(sField.Type) {
					continue
				}
				found := false
				index := 0
				for k, mField := range mergeFields {
					if mField.Name == sField.Name {
						found = true
						index = k
						break
					}
				}
				// not found , just add
				if !found {
					mergeFields = append(mergeFields, sField)
					continue
				}
				mergeFields[index].Type = deepMerge(mergeFields[index].Type, sField.Type)
			}
			resolved := reflect.StructOf(mergeFields)
			if isPtr {
				resolved = reflect.PtrTo(resolved)
			}
			resolvedText := resolved.String()
			_ = resolvedText
			return resolved
		case reflect.Map:
			resolved := reflect.MapOf(source.Key(), deepMerge(source.Elem(), dest.Elem()))
			resolvedText := resolved.String()
			_ = resolvedText
			return resolved
		case reflect.Slice:
			resolved := reflect.SliceOf(deepMerge(source.Elem(), dest.Elem()))
			resolvedText := resolved.String()
			_ = resolvedText
			return resolved
		}
	}
	// Different kinds: widen to whichever side can represent both. Ranking the
	// kinds makes this commutative — previously only int32/float64 was handled,
	// so int64 and float64 resolved to whichever record happened to be merged
	// first, and a field seen as both 1 and 1.5 could end up int64 (truncating
	// the value, and failing to decode it at all).
	if sRank, dRank := scalarRank(source), scalarRank(dest); sRank > 0 && dRank > 0 {
		if sRank >= dRank {
			return src
		}
		return dst
	}

	return src
}

// scalarRank orders scalar kinds narrowest to widest for deepMerge. 0 means the
// kind is not one we widen.
//
// Numeric widening (int32 -> int64 -> float64) is lossless enough to decode: a
// float value cannot be read back into an integer field at all, so the float
// must win. Bool and string share the ladder only to keep the outcome
// independent of record order; no Go scalar decodes both a string and a number,
// and no current SDE field mixes them.
func scalarRank(t reflect.Type) int {
	switch t.Kind() {
	case reflect.Bool:
		return 1
	case reflect.Int32:
		return 2
	case reflect.Int64:
		return 3
	case reflect.Float64:
		return 4
	case reflect.String:
		return 5
	}
	return 0
}
