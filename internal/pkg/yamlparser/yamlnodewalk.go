package yamlparser

import (
	"fmt"
	"reflect"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/go-openapi/inflect"
	"gopkg.in/yaml.v3"
)

func typeEmpty() reflect.Type {
	return reflect.TypeOf(struct{}{})
}

func isTypeEmpty(in reflect.Type) bool {
	if in.Kind() == reflect.Ptr {
		return in.Elem() == typeEmpty()
	}
	return in == typeEmpty()
}

func ptrValue(in interface{}) reflect.Type {
	return reflect.PtrTo(reflect.TypeOf(in))
}

// goFieldName reports the exported Go field name for a YAML key, and whether
// the key was already usable as one. Keys that need rewriting (UUIDs, dotted
// names, non-Latin text) signal a dictionary rather than a record, which the
// caller uses to pick map[string]T over a struct.
func goFieldName(key string) (name string, clean bool) {
	camel := inflect.Capitalize(inflect.Camelize(key))
	var b strings.Builder
	for _, r := range camel {
		if r == '_' || unicode.IsDigit(r) || unicode.IsLetter(r) {
			b.WriteRune(r)
		}
	}
	name = b.String()
	if name == "" {
		return "Field", false
	}
	runes := []rune(name)
	if !unicode.IsUpper(runes[0]) {
		// Leading digit, or a letter with no uppercase form (CJK); either way
		// the field would be unexported or syntactically invalid.
		upper := unicode.ToUpper(runes[0])
		if upper == runes[0] {
			return "F" + name, false
		}
		runes[0] = upper
		name = string(runes)
	}
	return name, name == camel
}

// keyKind classifies a YAML mapping's keys so the map/struct decision and the
// key type are derived from every key, not just the first one.
func keyKind(node *yaml.Node) (allUint, allNumeric, allCleanNames bool) {
	allUint, allNumeric, allCleanNames = true, true, true
	for i := 0; i < len(node.Content); i += 2 {
		v := node.Content[i].Value
		if _, err := strconv.ParseUint(v, 10, 32); err != nil {
			allUint = false
		}
		if _, err := strconv.ParseFloat(v, 64); err != nil {
			allNumeric = false
		}
		if _, clean := goFieldName(v); !clean {
			allCleanNames = false
		}
	}
	return
}

// mergedValues merges the value type of every entry in a mapping node.
func mergedValues(node *yaml.Node, depth int, mappings map[string]typeMapping) reflect.Type {
	values := nodeWalk(node.Content[1], depth+1, mappings, node.Content[0].Value)
	for i := 2; i < len(node.Content); i += 2 {
		values = deepMerge(values, nodeWalk(node.Content[i+1], depth+1, mappings, node.Content[i].Value))
	}
	return values
}

type typeMapping struct {
	IsPrefix bool
	IsSuffix bool
	AnyMatch bool
	IsType   reflect.Type
	WantType reflect.Type
}

func nodeWalk(node *yaml.Node, depth int, mappings map[string]typeMapping, name string) reflect.Type {
	if mappings == nil {
		mappings = make(map[string]typeMapping)
	}
	//switch node.Tag {
	//case "!!map":
	//	fmt.Printf("%d:%d %s>>> %s(%d) - %s\n", node.Line, node.Column, strings.Repeat("\t", depth), node.Tag, len(node.Content)/2, name)
	//case "!!seq":
	//	fmt.Printf("%d:%d %s>>> %s(%d) - %s\n", node.Line, node.Column, strings.Repeat("\t", depth), node.Tag, len(node.Content), name)
	//default:
	//	fmt.Printf("%d:%d %s>>> %s - %s\n", node.Line, node.Column, strings.Repeat("\t", depth), node.Tag, name)
	//}
	//defer fmt.Printf("%s<<< %s - %d\n", strings.Repeat("\t", depth), node.Tag, node.Kind)
	if node.Tag == "" {
		if len(node.Content) == 1 {
			return nodeWalk(node.Content[0], depth, mappings, "")
		}
	}

	switch node.Tag {
	case "!!null":
		return typeEmpty()
	case "!!binary":
		return reflect.TypeOf([]byte{})
	case "!!timestamp":
		return reflect.TypeOf(time.Time{})
	case "!!str":
		return ptrValue("string")
	case "!!bool":
		return ptrValue(true)
	case "!!int":
		return ptrValue(int32(0))
	case "!!float":
		return ptrValue(float64(0))
	case "!!map":
		mapping := make(map[string]bool)
		for i := 0; i < len(node.Content); i += 2 {
			mapping[node.Content[i].Tag] = true
		}
		if len(mapping) > 1 {
			panic(fmt.Sprintf("mixed key types %v in mapping at line %d column %d (key %q)",
				mapping, node.Line, node.Column, name))
		}
		if len(mapping) == 0 {
			return typeEmpty()
		}
		allUint, allNumeric, allCleanNames := keyKind(node)
		for k := range mapping {
			if k == "!!str" {
				// Decided from every key, not just the first: a mapping is only
				// numerically keyed if all of its keys are numbers.
				switch {
				case allUint:
					k = "!!int"
				case allNumeric:
					k = "!!float"
				case !allCleanNames:
					// Keys that cannot be Go field names (UUIDs, dotted paths)
					// mean this is a dictionary, not a record.
					return reflect.MapOf(reflect.TypeOf(""), mergedValues(node, depth, mappings))
				}
			}
			switch k {
			case "!!str":
				var fields []reflect.StructField
				used := make(map[string]int, len(node.Content)/2)
				for i := 0; i < len(node.Content); i += 2 {
					// fmt.Printf("%smap[%s(%s)]%s (allstring)\n", strings.Repeat("\t", depth), node.Content[i].Tag, node.Content[i].Value, node.Content[i+1].Tag)

					fieldName, _ := goFieldName(node.Content[i].Value)
					// Distinct YAML keys can camelize to one Go name; reflect
					// rejects duplicate fields, so suffix the later ones.
					if n := used[fieldName]; n > 0 {
						used[fieldName] = n + 1
						fieldName = fmt.Sprintf("%s_%d", fieldName, n+1)
					} else {
						used[fieldName] = 1
					}
					nodeType := nodeWalk(node.Content[i+1], depth+1, mappings, node.Content[i].Value)
					structTag := ""
					isPtr := false
					if nodeType.Kind() == reflect.Ptr {
						isPtr = true
						nodeType = nodeType.Elem()
						structTag = fmt.Sprintf(`yaml:"%s,omitempty"`, node.Content[i].Value)
					}

					switch nodeType.Kind() {
					case reflect.Struct:
						nodeType = reflect.PtrTo(nodeType)
						structTag = fmt.Sprintf(`yaml:"%s,omitempty"`, node.Content[i].Value)
					case reflect.Map, reflect.Slice:
						structTag = fmt.Sprintf(`yaml:"%s,omitempty"`, node.Content[i].Value)
					case reflect.Int32:
						switch fieldName {
						case "LocationID", "ItemID", "RecordID", "FleetID", "WingID", "SquadID", "StructureID", "ContextID", "RouteID", "PinID", "DestinationPinID", "SourcePinID", "Amount", "Waypoint", "Radius":
							nodeType = reflect.TypeOf(int64(0))
						}
						switch inflect.Singularize(fieldName) {
						case "LocationID", "ItemID", "RecordID", "FleetID", "WingID", "SquadID", "StructureID", "ContextID", "RouteID", "PinID", "DestinationPinID", "SourcePinID", "Amount", "Waypoint", "Radius":
							nodeType = reflect.TypeOf(int64(0))
						}
						if strings.Contains(fieldName, "Time") {
							nodeType = reflect.TypeOf(int64(0))
						}
					default:
						if structTag == "" {
							structTag = fmt.Sprintf(`yaml:"%s"`, node.Content[i].Value)
						}
					}
					for key, value := range mappings {
						matchName := false
						s, p := NameForType(fieldName)
						if value.AnyMatch && (strings.Contains(s, key) || strings.Contains(p, key)) {
							matchName = true
						}
						if !matchName && value.IsPrefix && (strings.HasPrefix(s, key) || strings.HasPrefix(p, key)) {
							matchName = true
						}
						if !matchName && value.IsSuffix && (strings.HasSuffix(s, key) || strings.HasSuffix(p, key)) {
							matchName = true
						}
						if !matchName && (s == key || p == key) {
							matchName = true
						}
						if matchName {
							if nodeType == value.IsType {
								nodeType = value.WantType
							}
						}
					}
					if isPtr {
						nodeType = reflect.PtrTo(nodeType)
					}
					fields = append(
						fields, reflect.StructField{
							Name: fieldName,
							Type: nodeType,
							Tag:  reflect.StructTag(structTag),
						},
					)
				}
				strRet := reflect.StructOf(fields)
				strRetName := strRet.String()
				_ = strRetName
				return strRet
			case "!!int":
				return reflect.MapOf(reflect.TypeOf(int32(0)), mergedValues(node, depth, mappings))
			case "!!float":
				return reflect.MapOf(reflect.TypeOf(float64(0)), mergedValues(node, depth, mappings))
			default:
				return typeEmpty()
			}
		}
		return typeEmpty()
	case "!!seq":
		if len(node.Content) == 0 {
			return reflect.SliceOf(typeEmpty())
		}
		tags := make(map[string]bool)
		for i := 0; i < len(node.Content); i++ {
			tags[node.Content[i].Tag] = true
		}
		// Nulls carry no type information. Ignoring them where anything else is
		// present keeps [null, {a: 1}] from depending on iteration order.
		if len(tags) > 1 {
			delete(tags, "!!null")
		}

		// Structured elements: merge every element rather than picking one tag.
		if tags["!!map"] || tags["!!seq"] {
			alltypes := make([]reflect.Type, 0, len(node.Content))
			for _, elems := range node.Content {
				el := nodeWalk(elems, depth+1, mappings, "")
				if el.Kind() == reflect.Ptr {
					el = el.Elem()
				}
				alltypes = append(alltypes, el)
			}
			return reflect.SliceOf(DeepMergeList(alltypes))
		}

		// Scalars resolve by fixed precedence, so the result never depends on
		// Go's randomized map iteration order.
		switch {
		case tags["!!str"]:
			// A quoted scalar that is entirely decimal is still treated as a
			// number, but only base 10 — probing base 16 turned any hex-looking
			// word ("de", "abc") into an integer.
			allNumeric, anyFloat := true, tags["!!float"]
			for _, c := range node.Content {
				if c.Tag == "!!null" {
					continue
				}
				if _, err := strconv.ParseInt(c.Value, 10, 64); err == nil {
					continue
				}
				if _, err := strconv.ParseFloat(c.Value, 64); err == nil {
					anyFloat = true
					continue
				}
				allNumeric = false
				break
			}
			if !allNumeric {
				return reflect.SliceOf(reflect.TypeOf(string("")))
			}
			if anyFloat {
				return reflect.SliceOf(reflect.TypeOf(float64(0)))
			}
			return reflect.SliceOf(reflect.TypeOf(int32(0)))
		case tags["!!float"]:
			return reflect.SliceOf(reflect.TypeOf(float64(0)))
		case tags["!!int"]:
			return reflect.SliceOf(reflect.TypeOf(int32(0)))
		case tags["!!bool"]:
			return reflect.SliceOf(reflect.TypeOf(true))
		case tags["!!timestamp"]:
			return reflect.SliceOf(reflect.TypeOf(time.Time{}))
		case tags["!!null"]:
			return reflect.SliceOf(typeEmpty())
		}
		return reflect.SliceOf(typeEmpty())
	default:
		return typeEmpty()
	}
}
