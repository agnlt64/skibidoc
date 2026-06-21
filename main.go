package main

import (
	"bytes"
	"fmt"
	"html/template"
	"os"
	"strings"
)

type Kind int

const (
	KIND_FUNC = 0
)

type Param struct {
	Name string
	Type string
	Desc string
}

type Doc struct {
	File   string
	Line   int
	Name   string
	Kind   Kind
	Desc   string
	Params []Param
}

func (d Doc) ParamsString() string {
	sb := strings.Builder{}

	for i, p := range d.Params {
		sb.WriteString(p.Type)
		sb.WriteRune(' ')
		sb.WriteString(p.Name)

		if i < len(d.Params) - 1 {
			sb.WriteString(", ")
		}
	}

	return sb.String()
}

type Docs struct {
	Doc []Doc
}

func newDoc() Doc {
	return Doc{}
}

func newParam() Param {
	return Param{}
}

func check(err error) {
	if err != nil {
		panic(err)
	}
}

func printParam(param Param) {
	fmt.Printf("@param %s %s %s\n", param.Type, param.Name, param.Desc)
}

func printDoc(doc Doc) {
	fmt.Printf("line %d: @doc %s\n@kind %s\n@desc %s\n", doc.Line, doc.Name, kindToString(doc.Kind), doc.Desc)
	for _, param := range doc.Params {
		printParam(param)
	}
}

func toKind(value string) Kind {
	switch value {
	case "func":
		return KIND_FUNC
	default:
		panic("invalid kind string")
	}
}

func kindToString(kind Kind) string {
	switch kind {
	case KIND_FUNC:
		return "func"
	default:
		panic("invalid kind value")
	}
}

func main() {
	if len(os.Args) < 3 {
		fmt.Printf("Usage:\n")
		fmt.Printf("%s <input> <html_output>\n", os.Args[0])
		os.Exit(1)
	}

	file := os.Args[1]
	raw, err := os.ReadFile(file)
	check(err)
	rawString := string(raw)

	docs := []Doc{}

	lines := []string{}
	for line := range strings.SplitSeq(rawString, "\n") {
		prefix := "// "
		if !strings.HasPrefix(line, prefix) {
			continue
		}
		lines = append(lines, line[len(prefix):])
	}

	idx := 0
	for {
		if idx >= len(lines) {
			break
		}
		line := lines[idx]
		lineNumber := 0
		for i, l := range strings.Split(rawString, "\n") {
			prefix := "// "
			if len(l) > len(prefix) && l[len(prefix):] == line {
				lineNumber = i + 1
			}
		}
		idx++
		docPrefix := "@doc "
		if strings.HasPrefix(line, docPrefix) {
			line = line[len(docPrefix):]
			doc := newDoc()
			doc.Name = line
			doc.File = file
			doc.Line = lineNumber

			kindPrefix := "@kind "
			descPrefix := "@desc "
			paramPrefix := "@param "
			for idx < len(lines) {
				line = lines[idx]
				if strings.HasPrefix(line, kindPrefix) {
					doc.Kind = toKind(line[len(kindPrefix):])
					idx++
				} else if strings.HasPrefix(line, descPrefix) {
					doc.Desc = line[len(descPrefix):]
					idx++
				} else if strings.HasPrefix(line, paramPrefix) {
					line = line[len(paramPrefix):]
					param := newParam()
					paramList := strings.Split(line, " ")
					if len(paramList) < 3 {
						panic("invalid param list specified")
					}
					param.Type = paramList[0]
					param.Name = paramList[1]
					param.Desc = strings.Join(paramList[2:], " ")
					doc.Params = append(doc.Params, param)
					idx++
				} else {
					break
				}
			}

			docs = append(docs, doc)
		}
	}

	for _, doc := range docs {
		printDoc(doc)
	}

	tmpl, err := template.ParseFiles("template.html")
	check(err)

	var outRaw bytes.Buffer
	err = tmpl.Execute(&outRaw, Docs{docs})
	check(err)

	outFileName := os.Args[2]
	err = os.WriteFile(outFileName, outRaw.Bytes(), 0755)
	check(err)

	fmt.Printf("generated %s\n", outFileName)
}
