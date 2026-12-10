// Package main реализует multichecker для статического анализа кода проекта.
//
// Механизм запуска:
// Для проверки всего проекта выполните команду из корня репозитория:
//
//	go run ./cmd/staticlint ./...
//
// Или соберите бинарный файл и запустите его:
//
//	go build -o staticlint ./cmd/staticlint
//	./staticlint ./...
//
// Состав анализаторов multichecker:
//  1. Стандартные статические анализаторы из пакета golang.org/x/tools/go/analysis/passes:
//     - assign: проверяет бесполезные присваивания;
//     - atomic: проверяет корректность использования пакета sync/atomic;
//     - bools: обнаруживает частые ошибки в булевых операторах;
//     - copylocks: проверяет ошибочную передачу мьютексов по значению;
//     - errorsas: проверяет корректность второго аргумента в errors.As;
//     - httpresponse: проверяет обработку ошибок при HTTP-запросах;
//     - loopclosure: проверяет захват переменных внешнего цикла во вложенных функциях;
//     - lostcancel: проверяет вызов функции отмены контекста context.WithCancel;
//     - nilfunc: проверяет бесполезные сравнения функций с nil;
//     - printf: проверяет соответствие форматных строк аргументам в функциях Printf;
//     - shadow: обнаруживает возможное затенение (shadowing) переменных;
//     - shift: проверяет побитовые сдвиги, превышающие ширину целого числа;
//     - sigchanyzer: проверяет использование небуферизованных каналов в signal.Notify;
//     - sortslice: проверяет корректность аргументов sort.Slice;
//     - stdmethods: проверяет сигнатуры стандартных методов (String, Read, Write и т.д.);
//     - structtag: проверяет корректность оформления тегов структур;
//     - tests: проверяет частые ошибки в объявлении тестов и примеров;
//     - unmarshal: проверяет передачу указателей и интерфейсов в функции Unmarshal/Decode;
//     - unreachable: обнаруживает недостижимый код;
//     - unsafeptr: проверяет корректность преобразований unsafe.Pointer;
//     - unusedresult: проверяет неиспользуемые результаты вызовов некоторых чистых функций.
//  2. Все анализаторы класса SA пакета staticcheck.io (honnef.co/go/tools/staticcheck):
//     выявляют баги, некорректное использование стандартной библиотеки и проблемы конкурентности.
//  3. Анализаторы других классов пакета staticcheck.io:
//     - класс S (simple, honnef.co/go/tools/simple): подсказывает, как упростить конструкции кода;
//     - класс ST (stylecheck, honnef.co/go/tools/stylecheck): проверяет соблюдение правил стиля кода Go.
//  4. Публичные сторонние анализаторы:
//     - ineffassign (github.com/gordonklaus/ineffassign): обнаруживает неиспользуемые присваивания переменным;
//     - bodyclose (github.com/timakin/bodyclose): проверяет, что тело HTTP-ответа (resp.Body) всегда закрывается.
//  5. Собственный анализатор noosexit (ExitCheckAnalyzer):
//     запрещает использование прямого вызова os.Exit в функции main пакета main.
package main

import (
	"go/ast"
	"go/types"
	"strings"

	"github.com/gordonklaus/ineffassign/pkg/ineffassign"
	"github.com/timakin/bodyclose/passes/bodyclose"
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/multichecker"
	"golang.org/x/tools/go/analysis/passes/assign"
	"golang.org/x/tools/go/analysis/passes/atomic"
	"golang.org/x/tools/go/analysis/passes/bools"
	"golang.org/x/tools/go/analysis/passes/copylock"
	"golang.org/x/tools/go/analysis/passes/errorsas"
	"golang.org/x/tools/go/analysis/passes/httpresponse"
	"golang.org/x/tools/go/analysis/passes/loopclosure"
	"golang.org/x/tools/go/analysis/passes/lostcancel"
	"golang.org/x/tools/go/analysis/passes/nilfunc"
	"golang.org/x/tools/go/analysis/passes/printf"
	"golang.org/x/tools/go/analysis/passes/shadow"
	"golang.org/x/tools/go/analysis/passes/shift"
	"golang.org/x/tools/go/analysis/passes/sigchanyzer"
	"golang.org/x/tools/go/analysis/passes/sortslice"
	"golang.org/x/tools/go/analysis/passes/stdmethods"
	"golang.org/x/tools/go/analysis/passes/structtag"
	"golang.org/x/tools/go/analysis/passes/tests"
	"golang.org/x/tools/go/analysis/passes/unmarshal"
	"golang.org/x/tools/go/analysis/passes/unreachable"
	"golang.org/x/tools/go/analysis/passes/unsafeptr"
	"golang.org/x/tools/go/analysis/passes/unusedresult"
	"honnef.co/go/tools/simple"
	"honnef.co/go/tools/staticcheck"
	"honnef.co/go/tools/stylecheck"
)

// анализатор, запрещающий прямой вызов os.Exit в функции main пакета main.
var ExitCheckAnalyzer = &analysis.Analyzer{
	Name: "noosexit",
	Doc:  "запрещает использовать прямой вызов os.Exit в функции main пакета main",
	Run:  runExitCheck,
}

func runExitCheck(pass *analysis.Pass) (any, error) {
	if pass.Pkg.Name() != "main" {
		return nil, nil
	}

	for _, file := range pass.Files {
		isGenerated := false
		for _, cg := range file.Comments {
			for _, c := range cg.List {
				if strings.HasPrefix(c.Text, "// Code generated") {
					isGenerated = true
					break
				}
			}
		}
		if isGenerated {
			continue
		}

		ast.Inspect(file, func(n ast.Node) bool {
			fn, isFuncDecl := n.(*ast.FuncDecl)
			if !isFuncDecl || fn.Name.Name != "main" {
				return true
			}

			ast.Inspect(fn.Body, func(bodyNode ast.Node) bool {
				call, isCall := bodyNode.(*ast.CallExpr)
				if !isCall {
					return true
				}
				sel, isSel := call.Fun.(*ast.SelectorExpr)
				if !isSel {
					return true
				}

				if pass.TypesInfo != nil {
					if fnObj, isFunc := pass.TypesInfo.Uses[sel.Sel].(*types.Func); isFunc {
						if fnObj.Pkg() != nil && fnObj.Pkg().Path() == "os" && fnObj.Name() == "Exit" {
							pass.Reportf(call.Pos(), "прямой вызов os.Exit в функции main пакета main запрещен")
						}
					}
					return true
				}

				ident, isIdent := sel.X.(*ast.Ident)
				if isIdent && ident.Name == "os" && sel.Sel.Name == "Exit" {
					pass.Reportf(call.Pos(), "прямой вызов os.Exit в функции main пакета main запрещен")
				}
				return true
			})

			return false
		})
	}

	return nil, nil
}

func main() {
	analyzers := []*analysis.Analyzer{
		assign.Analyzer,
		atomic.Analyzer,
		bools.Analyzer,
		copylock.Analyzer,
		errorsas.Analyzer,
		httpresponse.Analyzer,
		loopclosure.Analyzer,
		lostcancel.Analyzer,
		nilfunc.Analyzer,
		printf.Analyzer,
		shadow.Analyzer,
		shift.Analyzer,
		sigchanyzer.Analyzer,
		sortslice.Analyzer,
		stdmethods.Analyzer,
		structtag.Analyzer,
		tests.Analyzer,
		unmarshal.Analyzer,
		unreachable.Analyzer,
		unsafeptr.Analyzer,
		unusedresult.Analyzer,
	}
	for _, v := range staticcheck.Analyzers {
		if strings.HasPrefix(v.Analyzer.Name, "SA") {
			analyzers = append(analyzers, v.Analyzer)
		}
	}
	if len(simple.Analyzers) > 0 {
		analyzers = append(analyzers, simple.Analyzers[0].Analyzer)
	}
	for _, v := range stylecheck.Analyzers {
		if v.Analyzer.Name == "ST1016" {
			analyzers = append(analyzers, v.Analyzer)
		}
	}

	analyzers = append(analyzers, ineffassign.Analyzer, bodyclose.Analyzer)

	analyzers = append(analyzers, ExitCheckAnalyzer)

	multichecker.Main(analyzers...)
}
