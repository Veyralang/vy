package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/Veyralang/Veyra/bootstrap/internal/codegen"
	"github.com/Veyralang/Veyra/bootstrap/internal/diag"
	"github.com/Veyralang/Veyra/bootstrap/internal/ir"
	"github.com/Veyralang/Veyra/bootstrap/internal/lexer"
	"github.com/Veyralang/Veyra/bootstrap/internal/parser"
	"github.com/Veyralang/Veyra/bootstrap/internal/sema"
	"github.com/Veyralang/Veyra/bootstrap/internal/tools"
)

const veyraVersion = "0.1.0"

func main() {
	if len(os.Args) < 2 {
		printHelp()
		os.Exit(1)
	}
	cmd := os.Args[1]
	args := os.Args[2:]

	switch cmd {
	case "--version", "-V", "version":
		fmt.Printf("veyra %s (Veyra Bootstrap Compiler)\n", veyraVersion)
	case "--help", "-h", "help":
		printHelp()
	case "new":
		os.Exit(cmdNew(args))
	case "init":
		os.Exit(cmdInit())
	case "check":
		os.Exit(cmdCheck(args))
	case "build":
		os.Exit(cmdBuild(args))
	case "run":
		os.Exit(cmdRun(args))
	case "test":
		os.Exit(cmdTest(args))
	case "fmt":
		os.Exit(cmdFmt(args))
	case "lint":
		os.Exit(cmdLint(args))
	case "doc":
		os.Exit(cmdDoc(args))
	case "add":
		os.Exit(cmdAdd(args))
	case "remove":
		os.Exit(cmdRemove(args))
	case "update":
		os.Exit(cmdUpdate())
	case "clean":
		os.Exit(cmdClean())
	case "doctor":
		os.Exit(cmdDoctor())
	default:
		fmt.Fprintf(os.Stderr, "error: unknown command %q\n\n", cmd)
		printHelp()
		os.Exit(1)
	}
}

func printHelp() {
	fmt.Print(`Veyra Programming Language Toolchain (veyra ` + veyraVersion + `)

Usage:
  veyra <command> [arguments]

Commands:
  new <name>       Create a new Veyra project
  init             Initialize a Veyra project in the current directory
  check [file]     Type-check a .vy file without generating a binary
  build [file]     Compile a .vy file to a native executable
  run [file]       Compile and run a .vy file
  test [paths...]  Discover and run Veyra tests
  fmt [--check]    Format .vy source files
  lint [paths...]  Run static lint checks on .vy source files
  doc [paths...]   Generate Markdown API documentation from .vy files
  add <pkg> [spec] Add a dependency to veyra.toml
  remove <pkg>     Remove a dependency from veyra.toml
  update           Update veyra.lock from veyra.toml
  clean            Remove build artifacts
  doctor           Check toolchain, runtime, and standard library health
  --version        Print Veyra version
  --help           Print this help message
`)
}

func findVeyraHome() (runtimeDir, stdDir string) {
	if home := os.Getenv("VEYRA_HOME"); home != "" {
		r := filepath.Join(home, "runtime")
		s := filepath.Join(home, "std")
		if dirExists(r) && dirExists(s) {
			return r, s
		}
	}
	if exe, err := os.Executable(); err == nil {
		exeDir := filepath.Dir(exe)
		for _, base := range []string{exeDir, filepath.Dir(exeDir), filepath.Dir(filepath.Dir(exeDir))} {
			r := filepath.Join(base, "runtime")
			s := filepath.Join(base, "std")
			if dirExists(r) && dirExists(s) {
				return r, s
			}
		}
	}
	if cwd, err := os.Getwd(); err == nil {
		cur := cwd
		for {
			r := filepath.Join(cur, "runtime")
			s := filepath.Join(cur, "std")
			if dirExists(r) && dirExists(s) {
				return r, s
			}
			parent := filepath.Dir(cur)
			if parent == cur {
				break
			}
			cur = parent
		}
	}
	return "", ""
}

func dirExists(p string) bool {
	st, err := os.Stat(p)
	return err == nil && st.IsDir()
}

func resolveEntry(args []string) string {
	for _, a := range args {
		if !strings.HasPrefix(a, "-") {
			return a
		}
	}
	if m, err := tools.ParseManifest("veyra.toml"); err == nil && m.Entry != "" {
		return m.Entry
	}
	return "src/main.vy"
}

func compilePipeline(entry string, testMode bool) (*ir.Program, *sema.Checker, map[string][]string, *diag.Bag, error) {
	bag := &diag.Bag{}
	_, stdDir := findVeyraHome()
	cwd, _ := os.Getwd()
	loader := sema.NewLoader(cwd, stdDir, bag)
	mods, err := loader.LoadEntry(entry)
	if err != nil {
		return nil, nil, loader.Sources, bag, err
	}
	if bag.HasErrors() {
		return nil, nil, loader.Sources, bag, fmt.Errorf("syntax/load errors")
	}
	checker := sema.NewChecker(bag)
	checker.CheckModules(mods)
	if bag.HasErrors() {
		return nil, nil, loader.Sources, bag, fmt.Errorf("type errors")
	}
	irProg := ir.Lower(mods, checker)
	if err := ir.Validate(irProg, testMode); err != nil {
		return nil, nil, loader.Sources, bag, err
	}
	return irProg, checker, loader.Sources, bag, nil
}

func buildNative(entry, outPath string, release, testMode bool) error {
	irProg, checker, sources, bag, err := compilePipeline(entry, testMode)
	if bag.HasErrors() {
		fmt.Fprint(os.Stderr, bag.FormatAll(sources))
	}
	if err != nil {
		return err
	}
	runtimeDir, _ := findVeyraHome()
	if runtimeDir == "" {
		return fmt.Errorf("cannot locate Veyra runtime directory (set VEYRA_HOME)")
	}

	cCode := codegen.Generate(irProg, checker, testMode)
	tmpC := outPath + ".vy.c"
	if err := os.MkdirAll(filepath.Dir(outPath), 0755); err != nil {
		return err
	}
	if err := os.WriteFile(tmpC, []byte(cCode), 0644); err != nil {
		return err
	}
	defer os.Remove(tmpC)

	optFlag := "-O0"
	if release {
		optFlag = "-O2"
	}
	rtC := filepath.Join(runtimeDir, "veyra_runtime.c")
	gccArgs := []string{
		"-std=c11", optFlag, "-g",
		"-I" + runtimeDir,
		tmpC, rtC,
		"-o", outPath,
		"-lm", "-lpthread",
	}
	cmd := exec.Command("gcc", gccArgs...)
	out, gccErr := cmd.CombinedOutput()
	if gccErr != nil {
		return fmt.Errorf("native compilation failed:\n%s", string(out))
	}
	return nil
}

func cmdNew(args []string) int {
	if len(args) < 1 {
		fmt.Fprintln(os.Stderr, "usage: veyra new <project_name>")
		return 1
	}
	name := args[0]
	if err := tools.ScaffoldProject(name, filepath.Base(name)); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		return 1
	}
	fmt.Printf("Created Veyra project %q\n  cd %s\n  veyra run src/main.vy\n", name, name)
	return 0
}

func cmdInit() int {
	cwd, _ := os.Getwd()
	name := filepath.Base(cwd)
	if err := tools.ScaffoldProject(".", name); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		return 1
	}
	fmt.Printf("Initialized Veyra project %q\n", name)
	return 0
}

func cmdCheck(args []string) int {
	entry := resolveEntry(args)
	_, _, sources, bag, err := compilePipeline(entry, false)
	if len(bag.Items) > 0 {
		fmt.Fprint(os.Stderr, bag.FormatAll(sources))
	}
	if err != nil {
		fmt.Fprintf(os.Stderr, "check failed: %v\n", err)
		return 1
	}
	fmt.Printf("Checked %s: OK\n", entry)
	return 0
}

func cmdBuild(args []string) int {
	entry := resolveEntry(args)
	outPath := ""
	release := false
	for i := 0; i < len(args); i++ {
		if args[i] == "-o" && i+1 < len(args) {
			outPath = args[i+1]
			i++
		} else if args[i] == "--release" {
			release = true
		}
	}
	if outPath == "" {
		base := strings.TrimSuffix(filepath.Base(entry), ".vy")
		outPath = filepath.Join("build", base)
	}
	if err := buildNative(entry, outPath, release, false); err != nil {
		fmt.Fprintf(os.Stderr, "build failed: %v\n", err)
		return 1
	}
	fmt.Printf("Built %s -> %s\n", entry, outPath)
	return 0
}

func cmdRun(args []string) int {
	entry := resolveEntry(args)
	tmpBin, err := os.CreateTemp("", "veyra-run-*")
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		return 1
	}
	binPath := tmpBin.Name()
	tmpBin.Close()
	defer os.Remove(binPath)

	if err := buildNative(entry, binPath, false, false); err != nil {
		fmt.Fprintf(os.Stderr, "run failed: %v\n", err)
		return 1
	}
	runCmd := exec.Command(binPath)
	runCmd.Stdin = os.Stdin
	runCmd.Stdout = os.Stdout
	runCmd.Stderr = os.Stderr
	if err := runCmd.Run(); err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			return exitErr.ExitCode()
		}
		return 1
	}
	return 0
}

func cmdTest(args []string) int {
	var files []string
	roots := args
	if len(roots) == 0 {
		if dirExists("tests") {
			roots = []string{"tests"}
		} else {
			roots = []string{"src"}
		}
	}
	for _, r := range roots {
		_ = filepath.Walk(r, func(path string, info os.FileInfo, err error) error {
			if err != nil || info.IsDir() || !strings.HasSuffix(path, ".vy") {
				return nil
			}
			// Skip negative test fixtures
			if strings.Contains(path, string(filepath.Separator)+"negative"+string(filepath.Separator)) {
				return nil
			}
			data, err := os.ReadFile(path)
			if err == nil && strings.Contains(string(data), "test \"") {
				files = append(files, path)
			}
			return nil
		})
	}
	if len(files) == 0 {
		fmt.Println("No Veyra tests found.")
		return 0
	}

	failed := 0
	for _, f := range files {
		fmt.Printf("Running %s:\n", f)
		tmpBin, err := os.CreateTemp("", "veyra-test-*")
		if err != nil {
			fmt.Fprintf(os.Stderr, "  error: %v\n", err)
			failed++
			continue
		}
		binPath := tmpBin.Name()
		tmpBin.Close()
		if err := buildNative(f, binPath, false, true); err != nil {
			fmt.Fprintf(os.Stderr, "  compile error: %v\n", err)
			os.Remove(binPath)
			failed++
			continue
		}
		c := exec.Command(binPath)
		c.Stdout = os.Stdout
		c.Stderr = os.Stderr
		err = c.Run()
		os.Remove(binPath)
		if err != nil {
			failed++
		}
	}
	if failed > 0 {
		fmt.Fprintf(os.Stderr, "\n%d test suite(s) failed.\n", failed)
		return 1
	}
	fmt.Printf("\nAll %d test suite(s) passed.\n", len(files))
	return 0
}

func collectVyFiles(args []string) []string {
	var files []string
	targets := args
	if len(targets) == 0 {
		targets = []string{"."}
	}
	for _, t := range targets {
		info, err := os.Stat(t)
		if err != nil {
			continue
		}
		if !info.IsDir() {
			if strings.HasSuffix(t, ".vy") {
				files = append(files, t)
			}
			continue
		}
		_ = filepath.Walk(t, func(path string, fi os.FileInfo, err error) error {
			if err != nil || fi.IsDir() {
				return nil
			}
			if strings.Contains(path, "negative") || strings.HasPrefix(path, "build") {
				return nil
			}
			if strings.HasSuffix(path, ".vy") {
				files = append(files, path)
			}
			return nil
		})
	}
	return files
}

func cmdFmt(args []string) int {
	checkOnly := false
	var paths []string
	for _, a := range args {
		if a == "--check" {
			checkOnly = true
		} else {
			paths = append(paths, a)
		}
	}
	files := collectVyFiles(paths)
	needsFmt := 0
	for _, f := range files {
		data, err := os.ReadFile(f)
		if err != nil {
			continue
		}
		formatted := tools.FormatSource(string(data))
		if formatted != string(data) {
			if checkOnly {
				fmt.Fprintf(os.Stderr, "needs formatting: %s\n", f)
				needsFmt++
			} else {
				_ = os.WriteFile(f, []byte(formatted), 0644)
				fmt.Printf("Formatted %s\n", f)
			}
		}
	}
	if checkOnly && needsFmt > 0 {
		return 1
	}
	return 0
}

func cmdLint(args []string) int {
	files := collectVyFiles(args)
	warnings := 0
	for _, f := range files {
		data, err := os.ReadFile(f)
		if err != nil {
			continue
		}
		src := string(data)
		bag := &diag.Bag{}
		toks := lexer.New(f, src, bag).Tokenize()
		prog := parser.New(f, toks, bag).ParseProgram()
		tools.LintProgram(prog, bag)
		if len(bag.Items) > 0 {
			sources := map[string][]string{f: strings.Split(src, "\n")}
			fmt.Fprint(os.Stderr, bag.FormatAll(sources))
			warnings += len(bag.Items)
		}
	}
	if warnings == 0 {
		fmt.Printf("Linted %d file(s): no issues\n", len(files))
	}
	return 0
}

func cmdDoc(args []string) int {
	outDir := filepath.Join("docs", "api")
	var paths []string
	for i := 0; i < len(args); i++ {
		if args[i] == "-o" && i+1 < len(args) {
			outDir = args[i+1]
			i++
		} else {
			paths = append(paths, args[i])
		}
	}
	if len(paths) == 0 && dirExists("std") {
		paths = []string{"std"}
	}
	files := collectVyFiles(paths)
	if err := os.MkdirAll(outDir, 0755); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		return 1
	}
	for _, f := range files {
		data, err := os.ReadFile(f)
		if err != nil {
			continue
		}
		bag := &diag.Bag{}
		toks := lexer.New(f, string(data), bag).Tokenize()
		prog := parser.New(f, toks, bag).ParseProgram()
		md := tools.GenerateModuleDoc(prog)
		outFile := filepath.Join(outDir, strings.TrimSuffix(filepath.Base(f), ".vy")+".md")
		_ = os.WriteFile(outFile, []byte(md), 0644)
	}
	fmt.Printf("Generated documentation for %d file(s) in %s\n", len(files), outDir)
	return 0
}

func cmdAdd(args []string) int {
	if len(args) < 1 {
		fmt.Fprintln(os.Stderr, "usage: veyra add <package> [version|path:...]")
		return 1
	}
	m, err := tools.ParseManifest("veyra.toml")
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		return 1
	}
	spec := "0.1.0"
	if len(args) >= 2 {
		spec = args[1]
	}
	m.Dependencies[args[0]] = spec
	if err := tools.WriteManifest("veyra.toml", m); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		return 1
	}
	_ = tools.WriteLockfile(".", m)
	fmt.Printf("Added dependency %s = %q\n", args[0], spec)
	return 0
}

func cmdRemove(args []string) int {
	if len(args) < 1 {
		fmt.Fprintln(os.Stderr, "usage: veyra remove <package>")
		return 1
	}
	m, err := tools.ParseManifest("veyra.toml")
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		return 1
	}
	if _, ok := m.Dependencies[args[0]]; !ok {
		fmt.Fprintf(os.Stderr, "dependency %q not found in veyra.toml\n", args[0])
		return 1
	}
	delete(m.Dependencies, args[0])
	if err := tools.WriteManifest("veyra.toml", m); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		return 1
	}
	_ = tools.WriteLockfile(".", m)
	fmt.Printf("Removed dependency %s\n", args[0])
	return 0
}

func cmdUpdate() int {
	m, err := tools.ParseManifest("veyra.toml")
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		return 1
	}
	if err := tools.WriteLockfile(".", m); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		return 1
	}
	fmt.Println("Updated veyra.lock")
	return 0
}

func cmdClean() int {
	_ = os.RemoveAll("build")
	_ = os.RemoveAll(".veyra-cache")
	fmt.Println("Cleaned build artifacts")
	return 0
}

func cmdDoctor() int {
	fmt.Printf("Veyra Doctor (v%s)\n", veyraVersion)
	rt, std := findVeyraHome()
	fmt.Printf("  Runtime dir: %s\n", rt)
	fmt.Printf("  Stdlib dir:  %s\n", std)
	if gccPath, err := exec.LookPath("gcc"); err == nil {
		fmt.Printf("  C compiler:  %s\n", gccPath)
	} else {
		fmt.Println("  C compiler:  MISSING (gcc required for native builds)")
		return 1
	}
	if _, err := tools.ParseManifest("veyra.toml"); err == nil {
		fmt.Println("  Manifest:    veyra.toml (valid)")
	} else {
		fmt.Println("  Manifest:    none in current directory")
	}
	return 0
}
