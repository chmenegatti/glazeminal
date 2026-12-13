package main

import (
	"os"
	"strconv"
	"strings"
)

// Métricas da árvore de processos: este processo + WebKitWebProcess,
// WebKitNetworkProcess e o comando no PTY (todos descendentes).

const clkTck = 100.0

type procInfo struct {
	pid      int
	ppid     int
	cpu      float64 // segundos
	rssPages int64
}

func readProcs() map[int]procInfo {
	out := map[int]procInfo{}
	ents, _ := os.ReadDir("/proc")
	for _, e := range ents {
		pid, err := strconv.Atoi(e.Name())
		if err != nil {
			continue
		}
		b, err := os.ReadFile("/proc/" + e.Name() + "/stat")
		if err != nil {
			continue
		}
		s := string(b)
		i := strings.LastIndexByte(s, ')')
		if i < 0 {
			continue
		}
		f := strings.Fields(s[i+1:])
		if len(f) < 22 {
			continue
		}
		ppid, _ := strconv.Atoi(f[1])
		ut, _ := strconv.ParseFloat(f[11], 64)
		st, _ := strconv.ParseFloat(f[12], 64)
		rss, _ := strconv.ParseInt(f[21], 10, 64)
		out[pid] = procInfo{pid: pid, ppid: ppid, cpu: (ut + st) / clkTck, rssPages: rss}
	}
	return out
}

func tree() []procInfo {
	ps := readProcs()
	self := os.Getpid()
	var res []procInfo
	for pid, p := range ps {
		for q := pid; q > 1; q = ps[q].ppid {
			if q == self {
				res = append(res, p)
				break
			}
			if _, ok := ps[q]; !ok {
				break
			}
		}
	}
	return res
}

func treeCPU() float64 {
	t := 0.0
	for _, p := range tree() {
		t += p.cpu
	}
	return t
}

// treePSSMB soma o PSS (memória compartilhada dividida entre quem usa),
// que não conta em dobro as libs do WebKit.
func treePSSMB() float64 {
	var kb int64
	for _, p := range tree() {
		b, err := os.ReadFile("/proc/" + strconv.Itoa(p.pid) + "/smaps_rollup")
		if err != nil {
			continue
		}
		for _, ln := range strings.Split(string(b), "\n") {
			if strings.HasPrefix(ln, "Pss:") {
				f := strings.Fields(ln)
				v, _ := strconv.ParseInt(f[1], 10, 64)
				kb += v
			}
		}
	}
	return float64(kb) / 1024
}

func gtkStack() string {
	b, _ := os.ReadFile("/proc/self/maps")
	m := string(b)
	switch {
	case strings.Contains(m, "libgtk-4.so"):
		return "gtk4"
	case strings.Contains(m, "libgtk-3.so"):
		return "gtk3"
	}
	return "?"
}
