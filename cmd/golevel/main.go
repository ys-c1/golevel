package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"golevel/api"
	"golevel/internal/analysis"
	"golevel/internal/model"
)

const sample = "######\n#    #\n# @$.#\n#    #\n######\n"

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}
	switch os.Args[1] {
	case "solve":
		runSolve(os.Args[2:])
	case "precheck":
		runPrecheck(os.Args[2:])
	default:
		usage()
		os.Exit(2)
	}
}

func usage() {
	fmt.Fprintln(os.Stderr, "usage: golevel solve [--file level.txt] | precheck [--dir levels/]")
}

func runSolve(args []string) {
	fs := flag.NewFlagSet("solve", flag.ContinueOnError)
	path := fs.String("file", "", "关卡文件，留空用内置样例")
	if err := fs.Parse(args); err != nil {
		os.Exit(2)
	}
	text := sample
	if *path != "" {
		b, err := os.ReadFile(*path)
		if err != nil {
			fmt.Fprintln(os.Stderr, "read failed:", err)
			os.Exit(1)
		}
		text = string(b)
	}
	lv, err := api.Parse(text)
	if err != nil {
		fmt.Fprintln(os.Stderr, "parse failed:", err)
		os.Exit(1)
	}
	res, err := api.Solve(lv, api.DefaultOptions())
	if err != nil {
		fmt.Fprintln(os.Stderr, "solve failed:", err)
		os.Exit(1)
	}
	fmt.Printf("pushes=%d moves=%d boxes=%d\n", res.Pushes, res.Moves, len(lv.Boxes))
}

// levelFile 是一组中的一关：名称形如 g1-deadend/b2。
type levelFile struct {
	name string
	path string
}

func runPrecheck(args []string) {
	fs := flag.NewFlagSet("precheck", flag.ContinueOnError)
	dir := fs.String("dir", "levels", "关卡根目录，其下每个子目录是一组")
	if err := fs.Parse(args); err != nil {
		os.Exit(2)
	}
	groups := map[string][]levelFile{}
	var groupNames []string
	err := filepath.WalkDir(*dir, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		if filepath.Ext(path) != ".txt" {
			return nil
		}
		rel, err := filepath.Rel(*dir, path)
		if err != nil {
			return err
		}
		g := filepath.Dir(rel)
		if _, ok := groups[g]; !ok {
			groupNames = append(groupNames, g)
		}
		groups[g] = append(groups[g], levelFile{
			name: strings.TrimSuffix(rel, ".txt"),
			path: path,
		})
		return nil
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, "walk failed:", err)
		os.Exit(1)
	}
	sort.Strings(groupNames)
	for _, g := range groupNames {
		files := groups[g]
		sort.Slice(files, func(i, j int) bool { return files[i].name < files[j].name })
		fmt.Printf("== 组 %s ==\n", g)
		for _, lf := range files {
			b, err := os.ReadFile(lf.path)
			if err != nil {
				fmt.Fprintln(os.Stderr, "read failed:", err)
				os.Exit(1)
			}
			lv, err := api.Parse(string(b))
			if err != nil {
				fmt.Fprintln(os.Stderr, "parse failed:", lf.name, err)
				os.Exit(1)
			}
			rep := analysis.Build(lf.name, lv)
			bound := rep.CheckBound()
			fmt.Printf(
				"  [%s] 箱子数=%d |S|=%d 拐点T=%d 上界满足=%v\n",
				lf.name, rep.Boxes, bound.Freeze, bound.Turns, bound.Holds,
			)
			fmt.Printf("    S(行优先)=%s\n", analysis.FormatCoords(rep.Freeze))
			fmt.Printf("    拐点(行优先)=%s\n", analysis.FormatCoords(rep.Turns))
			if !bound.Holds {
				fmt.Printf("    越界格子=%s\n", analysis.FormatCoords(bound.Extras))
			}
			fmt.Printf("    非目标死端/孤立=%s 目标上死端=%s\n",
				analysis.FormatCoords(bound.NonGoalDeg),
				analysis.FormatCoords(rep.GoalDeadEnd))
			fmt.Printf("    简单死格D(反向可达)=%s |D|=%d S⊆D=%v\n",
				analysis.FormatCoords(rep.DeadSquares), len(rep.DeadSquares),
				subset(rep.Freeze, rep.DeadSquares))
			_, serr := api.Solve(lv, api.DefaultOptions())
			status := "可解"
			if serr != nil {
				status = "无解(" + serr.Error() + ")"
			}
			fmt.Printf("    求解器判定=%s\n", status)
		}
	}
}

// subset 检查 small 的每个坐标都在 big 中；两个切片均已按行优先排序。
func subset(small, big []model.Pos) bool {
	set := map[model.Pos]bool{}
	for _, p := range big {
		set[p] = true
	}
	for _, p := range small {
		if !set[p] {
			return false
		}
	}
	return true
}
