package swagger

import (
	"reflect"
	"strings"
	"unicode"
)

// typeName is the public component name of a Go type: PascalCase, without
// the package prefix and without a Dto/DTO suffix ("ChargesOverview").
// Instantiated generics keep both parts ("ActionResultRegisteredBody") so
// distinct instantiations never collide.
func typeName(t reflect.Type) string {
	if t.PkgPath() == "" && !strings.Contains(t.Name(), "[") {
		return ""
	}
	name := t.Name()
	if name == "" {
		text := t.String()
		base, arg, hasArg := strings.Cut(text, "[")
		if dot := strings.LastIndex(base, "."); dot >= 0 {
			base = base[dot+1:]
		}
		_ = arg
		_ = hasArg
		name = base
	}
	if open := strings.Index(name, "["); open >= 0 {
		inner := name[open+1 : len(name)-1]
		if dot := strings.LastIndex(inner, "."); dot >= 0 {
			inner = inner[dot+1:]
		}
		name = name[:open] + pascal(stripDtoSuffix(inner))
	}
	if name == "Dto" || name == "DTO" {
		return pkgSegment(t)
	}
	name = stripDtoSuffix(name)
	if name == "" {
		return ""
	}
	return pascal(name)
}

func stripDtoSuffix(name string) string {
	for _, suffix := range []string{"Dto", "DTO"} {
		if strings.HasSuffix(name, suffix) && len(name) > len(suffix) {
			return strings.TrimSuffix(name, suffix)
		}
	}
	return name
}

func pascal(name string) string {
	if name == "" {
		return ""
	}
	runes := []rune(name)
	runes[0] = unicode.ToUpper(runes[0])
	return string(runes)
}

func pkgSegment(t reflect.Type) string {
	parts := strings.Split(t.PkgPath(), "/")
	if len(parts) == 0 {
		return ""
	}
	return pascal(parts[len(parts)-1])
}

func parseJSONTag(tag, fieldName string) (string, string) {
	if tag == "" || tag == "-" {
		if tag == "-" {
			return "-", ""
		}
		return lowerFirst(fieldName), ""
	}
	name, options, _ := strings.Cut(tag, ",")
	if name == "" {
		name = lowerFirst(fieldName)
	}
	return name, options
}

func lowerFirst(name string) string {
	runes := []rune(name)
	if len(runes) == 0 {
		return name
	}
	runes[0] = unicode.ToLower(runes[0])
	return string(runes)
}
