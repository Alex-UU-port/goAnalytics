package main

import (
	"bufio"
	"encoding/json"
	"flag"
	"log"
	"math"
	"math/rand"
	"os"
	"time"

	"github.com/Alex-UU-port/goAnalytics/internal/analytics"
	"github.com/Alex-UU-port/goAnalytics/internal/model"
)

func main() {
	var (
		out         = flag.String("out", "synthetic_metrics.jsonl", "output file (jsonl)")
		in          = flag.String("in", "", "input file for -eval mode")
		count       = flag.Int("count", 10000, "total events")
		base        = flag.Float64("base", 500, "baseline RPS")
		sigma       = flag.Float64("sigma", 50, "stddev of baseline RPS")
		anomalyRate = flag.Float64("anomaly-rate", 0.05, "share of anomalies (0..1)")
		spikeSigma  = flag.Float64("spike-sigma", 5.0, "anomaly magnitude in sigmas")
		seed        = flag.Int64("seed", 42, "random seed")
		evalMode    = flag.Bool("eval", false, "evaluate detector on -in file")
		window      = flag.Int("window", 50, "window for evaluation")
		threshold   = flag.Float64("threshold", 2.0, "z-score threshold for evaluation")
	)
	flag.Parse()

	if *evalMode {
		runEval(*in, *window, *threshold)
		return
	}
	runGen(*out, *count, *base, *sigma, *anomalyRate, *spikeSigma, *seed)
}

func runGen(out string, count int, base, sigma, anomalyRate, spikeSigma float64, seed int64) {
	if anomalyRate < 0 || anomalyRate > 1 {
		log.Fatalf("anomaly-rate must be in [0,1], got %v", anomalyRate)
	}
	rnd := rand.New(rand.NewSource(seed))
	f, err := os.Create(out)
	if err != nil {
		log.Fatalf("create output: %v", err)
	}
	defer f.Close()
	w := bufio.NewWriter(f)
	defer w.Flush()
	enc := json.NewEncoder(w)

	ts := time.Now().Unix()
	anomalies := 0
	for i := 0; i < count; i++ {
		var rps float64
		isAnom := false
		if rnd.Float64() < anomalyRate {
			dir := 1.0
			if rnd.Intn(2) == 0 {
				dir = -1.0
			}
			rps = base + dir*spikeSigma*sigma
			if rps < 0 {
				rps = 0
			}
			isAnom = true
			anomalies++
		} else {
			rps = rnd.NormFloat64()*sigma + base
			if rps < 0 {
				rps = 0
			}
		}
		e := model.Event{
			Timestamp: ts + int64(i),
			CPU:       math.Round((rnd.Float64()*30+20)*100) / 100,
			RPS:       math.Round(rps*100) / 100,
			IsAnomaly: isAnom,
		}
		if err := enc.Encode(e); err != nil {
			log.Fatalf("encode: %v", err)
		}
	}
	log.Printf("generated %d events (%d anomalies, rate=%.3f) -> %s",
		count, anomalies, float64(anomalies)/float64(count), out)
}

func runEval(in string, window int, threshold float64) {
	if in == "" {
		log.Fatal("-eval requires -in")
	}
	f, err := os.Open(in)
	if err != nil {
		log.Fatalf("open input: %v", err)
	}
	defer f.Close()

	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 1024*1024), 1024*1024)
	var events []model.Event
	for sc.Scan() {
		var e model.Event
		if err := json.Unmarshal(sc.Bytes(), &e); err != nil {
			log.Fatalf("decode: %v", err)
		}
		events = append(events, e)
	}
	if err := sc.Err(); err != nil {
		log.Fatalf("scan: %v", err)
	}

	res := analytics.Evaluate(events, window, threshold)
	log.Printf("events=%d window=%d threshold=%.1f", len(events), window, threshold)
	log.Printf("TP=%d FP=%d FN=%d TN=%d", res.TP, res.FP, res.FN, res.TN)
	log.Printf("precision=%.4f recall=%.4f f1=%.4f accuracy=%.4f fp_rate=%.4f",
		res.Precision, res.Recall, res.F1, res.Accuracy, res.FPRate)

	// JSON-строка для парсинга в evaluate.sh
	b, _ := json.Marshal(res)
	os.Stdout.Write(b)
	os.Stdout.Write([]byte("\n"))
}
