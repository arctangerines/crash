// NOTE: For functions without returns, simply check if return is contained
// in the parameters
// NOTE: Functions need to be parsed first and then map things to the annotations
package main

import (
	"bufio"
	"fmt"
	"io"
	"log"
	"os"
	"os/exec"
	//"reflect"
	"strings"
	"text/template"
)

type ParamType int

func paramTypeMatcher(p string) (ParamType, string) {
	switch p {
	case "int":
		return T_INT, p
	case "int8":
		return T_INT8, p
	case "int16":
		return T_INT16, p
	case "int32":
		return T_INT32, p
	case "uint":
		return T_UINT, p
	case "uint8":
		return T_UINT8, p
	case "uint16":
		return T_UINT16, p
	case "uint32":
		return T_UINT32, p
	case "uint64":
		return T_UINT64, p
	case "string":
		return T_STRING, p
	case "error":
		return T_ERR, p
	}
	return T_COMPLEX128, "Type has not been defined"
}

// for overflow testing we can use less than t_uintptr and greater than t_int
// to ensure its something measurable
const (
	T_INT ParamType = iota
	T_INT8
	T_INT16
	T_INT32
	T_INT64
	T_UINT
	T_UINT8
	T_UINT16
	T_UINT32
	T_UINT64
	T_FLOAT32
	T_FLOAT64
	T_UINTPTR
	T_BOOL
	T_STRING
	T_BYTE
	T_RUNE
	T_COMPLEX64
	T_COMPLEX128
	T_ERR
)

type Limits struct {
	Lo string
	Hi string
}

var limitsVT = map[ParamType]Limits{
	T_INT:     {Lo: "-9223372036854775808", Hi: "9223372036854775807"},
	T_INT8:    {Lo: "-128", Hi: "127"},
	T_INT16:   {Lo: "-32768", Hi: "32767"},
	T_INT32:   {Lo: "-2147483648", Hi: "2147483647"},
	T_INT64:   {Lo: "-9223372036854775808", Hi: "9223372036854775807"},
	T_UINT:    {Lo: "0", Hi: "18446744073709551615"},
	T_UINT8:   {Lo: "0", Hi: "255"},
	T_UINT16:  {Lo: "0", Hi: "65535"},
	T_UINT32:  {Lo: "0", Hi: "4294967295"},
	T_UINT64:  {Lo: "0", Hi: "18446744073709551615"},
	T_FLOAT32: {Lo: "0", Hi: "255"}, // FIXME
	T_FLOAT64: {Lo: "0", Hi: "255"}, // FIXME
	T_STRING:  {Lo: "\"\"", Hi: "\" \""},
	T_ERR:     {Lo: "nil", Hi: "nil"},
}

func (p ParamType) String() string {
	switch p {
	case T_INT:
		return "T_INT"
	case T_INT8:
		return "T_INT8"
	case T_INT16:
		return "T_INT16"
	case T_INT32:
		return "T_INT32"
	case T_INT64:
		return "T_INT64"
	case T_UINT:
		return "T_UINT"
	case T_UINT8:
		return "T_UINT8"
	case T_UINT16:
		return "T_UINT16"
	case T_UINT32:
		return "T_UINT32"
	case T_UINT64:
		return "T_UINT64"
	case T_FLOAT32:
		return "T_FLOAT32"
	case T_FLOAT64:
		return "T_FLOAT64"
	case T_UINTPTR:
		return "T_UINTPTR"
	case T_BOOL:
		return "T_BOOL"
	case T_STRING:
		return "T_STRING"
	case T_BYTE:
		return "T_BYTE"
	case T_RUNE:
		return "T_RUNE"
	case T_COMPLEX64:
		return "T_COMPLEX64"
	case T_COMPLEX128:
		return "T_COMPLEX128"
	case T_ERR:
		return "T_ERR"
	default:
		return "Don't know the type"
	}
}

func sansan(s string) string {
	x := strings.Trim(s, " \t\n")
	return x
}

// The function gets mapped first then,
// we map the parameter values in the annotation to
// the parameters down here,
// so we jjust find this variable with the map
// then we add the value list
// FIXME: after adding all the values found to this value list
// we should verify that dimensions are correct, i.e.,
// if there is 3 annotations each one should have 3 values
type params struct {
	Name        string
	Datatype    ParamType
	DatatypeStr string
	Value       string
	Lims        Limits
	Fuzz        bool
	Overflow    bool
}

type testType int

const (
	PlainTest testType = iota
	CompleteTest
	FuzzTest
	OverflowTest
)

func (t testType) String() string {
	switch t {
	case PlainTest:
		return "PlainTest"
	case CompleteTest:
		return "CompleteTest"
	case OverflowTest:
		return "OverflowTest"
	default:
		return "Dont know the test type"
	}
}

type annotation struct {
	Str        string
	Kind       testType
	Parameters map[string]params
	Retvalue   string
	Fuzzing    bool
}

// maybe a list of parameters would be ok on this struct
type annotatedFunction struct {
	FunctionName      string
	FunctionStr       string
	MethodType        string
	Method            bool
	ReturnDatatype    ParamType
	ReturnDatatypeStr string
	CompOp            string // I dont think this should live here, because it changes all tests but also where else can u put it, doesnt make sense to have it on each annotastion?
	Annotations       []annotation
	SimpleParamList   []string // funnily enough, this helps circumvent the unordered map of golang
}

func NewAnnotation(s string, k testType) annotation {
	t := annotation{Str: s, Kind: k}
	t.Parameters = make(map[string]params)
	return t
}

func NewAnnotatedFunction() annotatedFunction {
	t := annotatedFunction{}
	return t
}

func (annfunc *annotatedFunction) Print() {
	fmt.Printf("Function Name: %v\n", annfunc.FunctionName)
	fmt.Printf("Function string: [%v]\n", annfunc.FunctionStr)
	fmt.Printf("Function return type: [%v]\n", annfunc.ReturnDatatype)
	fmt.Printf("Paramaters in this function: [%v]", annfunc.SimpleParamList)
	fmt.Println()
	fmt.Printf("Function annotations: \n")
	for _, x := range annfunc.Annotations {
		fmt.Printf("%v", x.Str)
		fmt.Printf("\t-\t")
		fmt.Printf("%v", x.Kind)
		fmt.Println()
		fmt.Printf("Return value: %v\n", x.Retvalue)
		fmt.Printf("\tFunction Parameters in template: \n")
		for _, v := range x.Parameters {
			fmt.Printf("\t\tName: %6v\n", v.Name)
			fmt.Printf("\t\tData type: %v\n", v.Datatype)
			fmt.Printf("\t\tValues: %3v\n", v.Value)
			fmt.Printf("\t\tFuzz? %3v\n", v.Fuzz)
			fmt.Printf("\t\tOverflow? %3v\n", v.Overflow)
			fmt.Println()
		}
		fmt.Println()
	}
}

// TODO: Fetcher
// FIXME: Add an error if the annotations are not one after the other and if
//
//	after the last annotation there is not a func
func fetcher(freader *bufio.Reader) []annotatedFunction {
	fmt.Fprintln(os.Stderr, "Fetching all annotations and their functions...")
	// FIXME: perhaps we can fetch on demand
	var v annotatedFunction
	var tempAnnotationArray []annotatedFunction
	for str, err := freader.ReadString('\n'); err != io.EOF; str, err = freader.ReadString('\n') {
		// FIXME: This cleanup is messy as hell
		clean := sansan(str)
		if strings.HasPrefix(clean, "//") {
			clean = clean[2:]
			clean = sansan(clean)
			if strings.HasPrefix(clean, "@test_of:") {
				temp_ann := NewAnnotation(clean, OverflowTest)
				v.Annotations = append(v.Annotations, temp_ann)
			} else if strings.HasPrefix(clean, "@test:") {
				temp_ann := NewAnnotation(clean, CompleteTest)
				v.Annotations = append(v.Annotations, temp_ann)
			} else {
				continue
			}
		} else if strings.HasPrefix(clean, "func") {
			// FIXME: we should catch and ignore methods aka functions
			// like func (v datatype) a(){}
			v.FunctionStr = clean
			tempAnnotationArray = append(tempAnnotationArray, v)
			v = NewAnnotatedFunction()
		}
	}
	return tempAnnotationArray
}

// TODO: Mapper
func (annfunc *annotatedFunction) mapper() {
	fmt.Fprintln(os.Stderr, "Mapping the annotations to the function...")
	// toks := strings.Split(annfunc.functionStr, " ")
	// fmt.Println(annfunc.functionStr)
	// NOTE: Skip if its a method
	var functionString string
	if strings.Count(annfunc.FunctionStr, "(") == 2 {
		firstCutMethod, secondCutMethod, _ := strings.Cut(annfunc.FunctionStr, ")")
		funcStr, methodVarType, _ := strings.Cut(firstCutMethod, "(") // var and type
		_, methodType, _ := strings.Cut(methodVarType, " ")           // only the type
		annfunc.MethodType = methodType
		annfunc.Method = true
		functionString = funcStr + secondCutMethod
	} else {
		functionString = annfunc.FunctionStr
	}
	// Only get what is in the parentheses
	// FIXME: change the trimzz name
	funcName, trimzz, _ := strings.Cut(functionString, "(")
	trimzz, rettypestring, _ := strings.Cut(trimzz, ")")
	rettypestring = strings.Trim(rettypestring, "{")
	rettypestring = sansan(rettypestring)

	annfunc.ReturnDatatype, annfunc.ReturnDatatypeStr = paramTypeMatcher(rettypestring)
	_, funcName, _ = strings.Cut(funcName, "func")
	funcName = sansan(funcName)
	annfunc.FunctionName = funcName
	// fmt.Println(trimzz)
	toks := strings.Split(trimzz, ",")
	// NOTE: First map the parameters
	for i, v := range toks {
		toks[i] = strings.Trim(v, " \t")
		tok_pair := strings.Split(toks[i], " ")

		//FIXME: check that theres a variable and a type
		// if not we do something else,
		// though for now we ignore this
		// if len(tok_pair) == 2 {
		// }

		par := params{Name: tok_pair[0]}
		par.Datatype, par.DatatypeStr = paramTypeMatcher(tok_pair[1])
		par.Lims = limitsVT[par.Datatype]
		for j, _ := range annfunc.Annotations {
			annfunc.Annotations[j].Parameters[par.Name] = par
			// just grab the name
		}
		annfunc.SimpleParamList = append(annfunc.SimpleParamList, tok_pair[0])
	}
	// FIXME: handle errors (make errors happen? lol)
	// when it cant find anything after where
	// or return
	// adding error when the formatting is wrong
	// maybe this is done first
	// NOTE: This looks for the paramters in the annotations and
	// places their values in the parameters map
	for i, v := range annfunc.Annotations {
		_, temp, _ := strings.Cut(v.Str, ":")
		values, results, found := strings.Cut(temp, "where return")
		if !found {
			//	values, results, _ := strings.Cut(temp, "where return")
		}
		values = sansan(values)
		tokz_val := strings.Split(values, ",")
		// Separate by test type
		switch v.Kind {
		case PlainTest:
			continue
		case OverflowTest:
			for _, t := range tokz_val {
				s := sansan(t)
				//	tok_var := strings.Split(s, ",")

				temp_param, check := annfunc.Annotations[i].Parameters[s]
				if check == false {
					log.Println(v)
					log.Fatalf("Key [%v] not found...\n", s)
				}
				temp_param.Overflow = true
				annfunc.Annotations[i].Parameters[s] = temp_param
			}
		case FuzzTest:
			fallthrough
		case CompleteTest:
			for _, t := range tokz_val {
				//FIXME: Fuzzing needs to be added here
				s := sansan(t)
				enableFuzz := false
				if strings.HasPrefix(s, "fuzz(") {
					_, s, _ = strings.Cut(s, "fuzz(")
					s, _, _ = strings.Cut(s, ")")
					enableFuzz = true
					annfunc.Annotations[i].Fuzzing = true
					annfunc.Annotations[i].Kind = FuzzTest
				}
				tok_val_pair := strings.Split(s, "->")
				if tok_val_pair[0] == s {
					log.Println(v)
					log.Fatalf("Error parsing [%v] parameter in annotation\n", s)
					fmt.Println(tok_val_pair)
				}
				// find the parameter and assign the value
				// temp_param, check := annfunc.Annotations[i].Parameters[tok_val_pair[0]]
				//NOTE: Find the paramter
				temp_param, check := annfunc.Annotations[i].Parameters[tok_val_pair[0]]
				if check == false {
					log.Println(v)
					log.Fatalf("Key [%v] not found...\n", tok_val_pair[0])
				}
				// Note: Assign the value of this paramter to this annotation
				temp_param.Value = tok_val_pair[1]
				if enableFuzz {
					temp_param.Fuzz = true
				}
				annfunc.Annotations[i].Parameters[tok_val_pair[0]] = temp_param
				// annfunc.Parameters[tok_val_pair[0]] = temp_param
			}
			// fmt.Println(tokz_val)
		}
		results = sansan(results)
		switch results[:2] {
		// the comparison operator
		// this has to be the opposite of whats there, since
		// we have to test for failure, not success
		// aka we just need the logical opposites
		case "eq":
			annfunc.CompOp = "!="
		case "ne":
			annfunc.CompOp = "=="
		case "lt":
			annfunc.CompOp = ">="
		case "gt":
			annfunc.CompOp = "<="
		case "le":
			annfunc.CompOp = ">"
		case "ge":
			annfunc.CompOp = "<"
		}
		simpleres := results[2:]
		simpleres = sansan(simpleres)
		annfunc.Annotations[i].Retvalue = simpleres
	}
	// annfunc.Print()
}

// TODO: Builder
// build the functions here
// start my inserting the foo(1,2,3)
// then whatever surrounds it
// this down here needs to be ran once
// FIXME: add the comparison operator
const COMPLETETESTTMPL = `
func Test{{.FunctionName}}(t *testing.T) {
	{{- if .Method -}}
	var mVar {{.MethodType}}
	{{end}}
	cases := []struct {
		name string {{range (index .Annotations 0).Parameters}}
		{{.Name}} {{.DatatypeStr}} {{end}}
		want {{.ReturnDatatypeStr}}
	}{
		{{range $i, $v := .Annotations}}
		{
			name: "Case{{$i}}",
			{{range .Parameters}}
			{{.Name}}: {{.Value}}, {{end}}
			want: {{.Retvalue}},
		},
		{{end}}
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if v :=  {{- if .Method -}} mVar.{{- end -}}{{.FunctionName}}({{range .SimpleParamList}}c.{{.}}, {{end}}); v {{.CompOp}} c.want {
	
	
				t.Errorf("[%v] -> %v | Expected %v", c.name, v, c.want)
			}
		})
	}
}
`

// TODO: Could add a Logf above the Errof
const FUZZTESTTMPL = `
{{range $i, $v := .Bann}}
func Fuzz{{.FunctionName}}{{$i}}(f *testing.F) {
	{{- if .Method -}}
	var mVar {{.MethodType}}
	{{end}}
	name := "Fuzzy{{.FunctionName}}{{$i}}"
	{{range .Parameters}}
	var {{.Name}} {{.DatatypeStr}} = {{.Value}}{{end}}
	var want {{.ReturnDatatypeStr}} = {{.Retvalue}}

	f.Add({{range .FuzzParameters}}{{.DatatypeStr}}({{.Value}}),{{end}} )

	f.Fuzz(func(t *testing.T, {{range .FuzzParameters}}{{.Name}} {{.DatatypeStr}},{{end}}) {
		v := {{- if .Method -}} mVar.{{- end -}}{{.FunctionName}}({{range .SimpleParamList}}{{.}},{{end}})
		if v {{.CompOp}} want {
			t.Errorf("[%v] -> %v | Expected %v", name, v, want)
		}
	})
}
{{end}}
`

const OVFLOWTESTTMPL = `
func Test{{.FunctionName}}Overflow(t *testing.T) {
	{{- if .Method -}}
	var mVar {{.MethodType}}
	{{end}}
	cases := []struct {
		name string {{range (index .Annotations 0).Parameters}}
		{{.Name}} {{.DatatypeStr}} {{end}}
		want {{.ReturnDatatypeStr}}
	}{
		{{range $i, $v := .Annotations}}
		{
			name: "CaseLo{{$i}}",
			{{range .Parameters}}
			{{.Name}}: {{.Lims.Lo}}, {{end}}
			want: {{.Retvalue}},
		},
		{{end}}
		{{range $i, $v := .Annotations}}
		{
			name: "CaseHi{{$i}}",
			{{range .Parameters}}
			{{.Name}}: {{.Lims.Hi}}, {{end}}
			want: {{.Retvalue}},
		},
		{{end}}
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if v := {{- if .Method -}} mVar.{{- end -}}{{.FunctionName}}({{range .SimpleParamList}}c.{{.}}, {{end}}); v {{.CompOp}} c.want {
				t.Errorf("[%v] -> %v | Expected %v", c.name, v, c.want)
			}
		})
	}
}
`

type ofTestWrapper struct {
	afuncs annotatedFunction
	lims   map[ParamType]Limits
}

// We have to do this workaround to basically achieve
// easier ranging of values
type builderAnnFunc struct {
	CompOp            string
	FunctionName      string
	FunctionStr       string
	ReturnDatatype    ParamType
	ReturnDatatypeStr string
	// Annotation        annotation
	Str             string
	Kind            testType
	Parameters      []params
	FuzzParameters  []params
	Retvalue        string
	Fuzzing         bool
	SimpleParamList []string
	Method          bool
	MethodType      string
}
type bafs struct {
	Bann []builderAnnFunc
}

// Might have to add another struct that is just an array of thta struct

func (annfunc *annotatedFunction) builder(outF *os.File) {
	if annfunc.ReturnDatatypeStr == "" {
		fmt.Println("Skipping mapper...")
		return
	}
	ctt := template.Must(template.New("CompleteTestTmpl").Parse(COMPLETETESTTMPL))
	ftt := template.Must(template.New("FuzzTestTmpl").Parse(FUZZTESTTMPL))
	ott := template.Must(template.New("OverflowTestTmpl").Parse(OVFLOWTESTTMPL))
	var plainAnn []annotation
	var completeAnn []annotation
	var overflowAnn []annotation
	var fuzzAnn bafs
	tempAnnfunc := annfunc
	for _, v := range annfunc.Annotations {
		switch v.Kind {
		case CompleteTest:
			completeAnn = append(completeAnn, v)
		case OverflowTest:
			overflowAnn = append(overflowAnn, v)
		case FuzzTest:
			buildann_t := builderAnnFunc{}
			buildann_t.CompOp = annfunc.CompOp
			buildann_t.FunctionName = annfunc.FunctionName
			buildann_t.FunctionStr = annfunc.FunctionStr
			buildann_t.ReturnDatatype = annfunc.ReturnDatatype
			buildann_t.ReturnDatatypeStr = annfunc.ReturnDatatypeStr
			buildann_t.Method = annfunc.Method
			buildann_t.MethodType = annfunc.MethodType
			// buildann_t.Annotation = v
			buildann_t.SimpleParamList = annfunc.SimpleParamList

			buildann_t.Str = v.Str
			buildann_t.Kind = v.Kind
			buildann_t.Retvalue = v.Retvalue
			buildann_t.Fuzzing = v.Fuzzing
			for _, x := range v.Parameters {
				if x.Fuzz {
					buildann_t.FuzzParameters = append(buildann_t.FuzzParameters, x)
				} else {
					buildann_t.Parameters = append(buildann_t.Parameters, x)
				}
			}
			fuzzAnn.Bann = append(fuzzAnn.Bann, buildann_t)

		case PlainTest:
			plainAnn = append(plainAnn, v)
		}
	}
	if len(completeAnn) != 0 {
		tempAnnfunc.Annotations = completeAnn
		ctt.Execute(outF, tempAnnfunc)
	}
	if len(fuzzAnn.Bann) != 0 {
		ftt.Execute(outF, fuzzAnn)
	}
	if len(overflowAnn) != 0 {
		tempAnnfunc.Annotations = overflowAnn
		ott.Execute(outF, tempAnnfunc)
	}
}
func main() {
	f, _ := os.Open(os.Args[1])
	testFileName, _, _ := strings.Cut(os.Args[1], ".")
	testFileName += "_test.go"
	fmt.Println(testFileName)
	testFile, err := os.OpenFile(testFileName, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0644)
	if err != nil {
		log.Printf("Could not open file for writing")
		log.Fatal(err)
	}
	freader := bufio.NewReader(f)
	annfuncs := fetcher(freader)
	// for _, v := range annfuncs {
	//	v.Print()
	// }
	// FIXME: this has to be smarter lol
	const imp = `
	package main
	import (
		"testing"
	)`
	fmt.Fprint(testFile, imp)
	for i, v := range annfuncs {
		log.Printf("Annfunc %v\n", i)
		v.mapper()
		v.builder(testFile)
	}
	// annfuncs[2].mapper()
	// annfuncs[2].builder(testFile)
	output, err := exec.Command("go", "fmt", testFileName).Output()
	if err != nil {
		log.Printf("Formatting failed with output: %v", output)
		log.Fatal(err)
	}
}
