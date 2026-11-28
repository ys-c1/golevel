// memprobe 命令：测量前向/后向分层 BFS 的节点增长与堆占用。
//
//	go run ./cmd/memprobe layers <关卡> <最大层号>
//	go run ./cmd/memprobe bidir  <关卡> <前向层号> <后向层号>
package main

import (
	"fmt"
	"os"
	"strconv"

	"golevel/internal/grid"
	"golevel/internal/model"
)

func mustLevel(path string) *model.Level {
	b, err := os.ReadFile(path)
	if err != nil {
		panic(err)
	}
	lv, err := grid.Parse(string(b))
	if err != nil {
		panic(err)
	}
	return lv
}

func atoi(s string) int {
	n, err := strconv.Atoi(s)
	if err != nil {
		panic(err)
	}
	return n
}

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "subcommand: layers | bidir")
		os.Exit(2)
	}
	switch os.Args[1] {
	case "layers":
		cmdLayers(os.Args[2:])
	case "bidir":
		cmdBidir(os.Args[2:])
	case "meet":
		cmdMeet(os.Args[2:])
	default:
		fmt.Fprintln(os.Stderr, "unknown subcommand")
		os.Exit(2)
	}
}

func cmdLayers(args []string) {
	lv := mustLevel(args[0])
	maxDepth := atoi(args[1])
	fwdRoot := []fstate{{player: lv.Player, boxes: posBoxes(lv.Boxes)}}
	run := func(name string, roots []fstate, succ succFunc) {
		rep := layeredBFS(lv, name, roots, maxDepth, succ)
		fmt.Printf("== %s ==  level %dx%d boxes=%d goals=%d\n", name, lv.Rows, lv.Cols, len(lv.Boxes), len(lv.Goals))
		fmt.Println("depth,cum,new,raw,effBranch,rawPerNode,heapKB,bytesPerNode")
		prev := 0
		for _, l := range rep.Layers {
			eff, rpn := 0.0, 0.0
			if l.Depth > 0 {
				if prev > 0 {
					eff = float64(l.NewNodes) / float64(prev)
					rpn = float64(l.RawTrans) / float64(prev)
				}
			}
			bpn := 0.0
			if l.CumNodes > 0 {
				bpn = float64(l.HeapBytes) / float64(l.CumNodes)
			}
			fmt.Printf("%d,%d,%d,%d,%.4f,%.4f,%.1f,%.1f\n",
				l.Depth, l.CumNodes, l.NewNodes, l.RawTrans, eff, rpn,
				float64(l.HeapBytes)/1024, bpn)
			prev = l.CumNodes
		}
	}
	run("forward", fwdRoot, forwardSucc)
	run("backward", backwardRoots(lv), backwardSucc)
}

func cmdBidir(args []string) {
	lv := mustLevel(args[0])
	df, db := atoi(args[1]), atoi(args[2])
	fwdRoot := []fstate{{player: lv.Player, boxes: posBoxes(lv.Boxes)}}

	base := heapLive()
	frep := layeredBFS(lv, "forward", fwdRoot, df, forwardSucc)
	hf := heapLive()
	brep := layeredBFS(lv, "backward", backwardRoots(lv), db, backwardSucc)
	hfb := heapLive()

	fn := frep.Layers[len(frep.Layers)-1].CumNodes
	bn := brep.Layers[len(brep.Layers)-1].CumNodes
	fmt.Printf("baseHeap=%.1fKB afterForward=%.1fKB afterBoth=%.1fKB\n",
		float64(base)/1024, float64(hf)/1024, float64(hfb)/1024)
	fmt.Printf("fwdNodes=%d bwdNodes=%d total=%d\n", fn, bn, fn+bn)
	fmt.Printf("marginalBytesPerNode=%.2f peakMiB=%.3f\n",
		float64(hfb-base)/float64(fn+bn), float64(hfb)/(1024*1024))
}

func cmdMeet(args []string) {
	lv := mustLevel(args[0])
	maxDepth := atoi(args[1])
	sum, df, db, hit := meet(lv, maxDepth)
	if !hit {
		fmt.Printf("no meeting within depth %d\n", maxDepth)
		return
	}
	fmt.Printf("meet at totalDepth=%d forward=%d backward=%d\n", sum, df, db)
}

