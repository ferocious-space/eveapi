package yamlparser

import (
	"reflect"
	"testing"
	"time"

	"gopkg.in/yaml.v3"
)

var yamlString = `
items: [6, 7, 8, 9, 10]  
name: [six, seven, eight, nine, ten]
weird:
- map: [1, 2, 3]
- map: [4, 5.0, 6]
- map: [7, 8, 9]
itemstwo:  
  - values:  
      value1:   
      value 2:  
      value 3:   
  - other values:  
      key: value
str1: null  
str2: ~
Flow style: { Clark: 1.1, Brian: 3, Oren: -0.23  }
student2:   
  fatherName: "William"    
  motherName: "Marry"
  subjectDetails:   
    subject1: 70  
    subject2: 100 
    grade: 5.6
    score: true
    test:
    - 1
    - 0.1
canonical:        2001-12-15T02:59:43.1Z
valid_iso8601:    2001-12-14t21:59:43.10-05:00
space_separated:  2001-12-14 21:59:43.10 -5
no_time_zone: 2001-12-15 2:59:43.10
date: 2002-12-14
canonicalb: !!binary "\
 R0lGODlhDAAMAIQAAP//9/X17unp5WZmZgAAAOfn515eXvPz7Y6OjuDg4J+fn5\
 OTk6enp56enmlpaWNjY6Ojo4SEhP/++f/++f/++f/++f/++f/++f/++f/++f/+\
 +f/++f/++f/++f/++f/++SH+Dk1hZGUgd2l0aCBHSU1QACwAAAAADAAMAAAFLC\
 AgjoEwnuNAFOhpEMTRiggcz4BNJHrv/zCFcLiwMWYNG84BwwEeECcgggoBADs="
generic: !!binary |
 R0lGODlhDAAMAIQAAP//9/X17unp5WZmZgAAAOfn515eXvPz7Y6OjuDg4J+fn5
 OTk6enp56enmlpaWNjY6Ojo4SEhP/++f/++f/++f/++f/++f/++f/++f/++f/+
 +f/++f/++f/++f/++f/++SH+Dk1hZGUgd2l0aCBHSU1QACwAAAAADAAMAAAFLC
 AgjoEwnuNAFOhpEMTRiggcz4BNJHrv/zCFcLiwMWYNG84BwwEeECcgggoBADs=
ints:
  canonical: 12345
  decimal: +12345
  octal: 0o14
  hexadecimal: 0xC
floats:
  canonical: 1.23015e+3
  exponential: 12.3015e+02
  fixed: 1230.15
  negative infinity: -.inf
  not a number: .nan
misc:
  - null:
  - booleans: [ true, false ]
  - string: '012345'
fla:
  - 5:
      asd: 1
      asd2: 2
  - 6:
      asd: 1
      asd2: 2
`

func must(y *yaml.Node, err error) *yaml.Node {
	if err != nil {
		panic(err)
	}
	return y
}

func Test_nodeWalk(t *testing.T) {
	type args struct {
		node     *yaml.Node
		depth    int
		mappings map[string]typeMapping
	}
	tests := []struct {
		name string
		args args
		want reflect.Type
	}{
		{name: "default", args: args{
			node:     must(YamlString(yamlString)),
			depth:    0,
			mappings: nil,
		}, want: reflect.TypeOf(struct {
			Items []int32  "yaml:\"items,omitempty\""
			Name  []string "yaml:\"name,omitempty\""
			Weird []struct {
				Map []float64 "yaml:\"map,omitempty\""
			} "yaml:\"weird,omitempty\""
			Itemstwo []struct {
				Values *struct {
					Value1 *struct{} "yaml:\"value1,omitempty\""
					Value2 *struct{} "yaml:\"value 2,omitempty\""
					Value3 *struct{} "yaml:\"value 3,omitempty\""
				} "yaml:\"values,omitempty\""
				OtherValues *struct {
					Key *string "yaml:\"key,omitempty\""
				} "yaml:\"other values,omitempty\""
			} "yaml:\"itemstwo,omitempty\""
			Str1      *struct{} "yaml:\"str1,omitempty\""
			Str2      *struct{} "yaml:\"str2,omitempty\""
			FlowStyle *struct {
				Clark *float64 "yaml:\"Clark,omitempty\""
				Brian *int32   "yaml:\"Brian,omitempty\""
				Oren  *float64 "yaml:\"Oren,omitempty\""
			} "yaml:\"Flow style,omitempty\""
			Student2 *struct {
				FatherName     *string "yaml:\"fatherName,omitempty\""
				MotherName     *string "yaml:\"motherName,omitempty\""
				SubjectDetails *struct {
					Subject1 *int32    "yaml:\"subject1,omitempty\""
					Subject2 *int32    "yaml:\"subject2,omitempty\""
					Grade    *float64  "yaml:\"grade,omitempty\""
					Score    *bool     "yaml:\"score,omitempty\""
					Test     []float64 "yaml:\"test,omitempty\""
				} "yaml:\"subjectDetails,omitempty\""
			} "yaml:\"student2,omitempty\""
			Canonical      *time.Time "yaml:\"canonical,omitempty\""
			ValidIso8601   *time.Time "yaml:\"valid_iso8601,omitempty\""
			SpaceSeparated *string    "yaml:\"space_separated,omitempty\""
			NoTimeZone     *time.Time "yaml:\"no_time_zone,omitempty\""
			Date           *time.Time "yaml:\"date,omitempty\""
			Canonicalb     []uint8    "yaml:\"canonicalb,omitempty\""
			Generic        []uint8    "yaml:\"generic,omitempty\""
			Ints           *struct {
				Canonical   *int32 "yaml:\"canonical,omitempty\""
				Decimal     *int32 "yaml:\"decimal,omitempty\""
				Octal       *int32 "yaml:\"octal,omitempty\""
				Hexadecimal *int32 "yaml:\"hexadecimal,omitempty\""
			} "yaml:\"ints,omitempty\""
			Floats *struct {
				Canonical        *float64 "yaml:\"canonical,omitempty\""
				Exponential      *float64 "yaml:\"exponential,omitempty\""
				Fixed            *float64 "yaml:\"fixed,omitempty\""
				NegativeInfinity *float64 "yaml:\"negative infinity,omitempty\""
				NotANumber       *float64 "yaml:\"not a number,omitempty\""
			} "yaml:\"floats,omitempty\""
			Misc []struct {
				Booleans []bool  "yaml:\"booleans,omitempty\""
				String   *string "yaml:\"string,omitempty\""
			} "yaml:\"misc,omitempty\""
			Fla []map[int32]struct {
				Asd  *int32 "yaml:\"asd,omitempty\""
				Asd2 *int32 "yaml:\"asd2,omitempty\""
			} "yaml:\"fla,omitempty\""
		}{})},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := nodeWalk(tt.args.node, tt.args.depth, tt.args.mappings, ""); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("nodeWalk() = %v\n want %v", got, tt.want)
			}
		})
	}
}
