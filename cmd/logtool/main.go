package main

import (
	"bufio"
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"strings"

	"cli-log-tool/internal/analyzer"
	"cli-log-tool/internal/reporter"
	"cli-log-tool/internal/rules"
)

type AppConfig struct {
	RulesPath string
	OutputCSV string
	Files     []string
	DryRun    bool
}

func main() {
	if len(os.Args) > 1 {
		runNonInteractive()
		return
	}
	runInteractive()
}

func runNonInteractive() {
	rulePath := flag.String("rules", "configs/rules.yml", "Path to rules YAML")
	filesArg := flag.String("files", "", "Comma-separated log file paths")
	tail := flag.Bool("tail", false, "Enable tail (follow) mode")
	output := flag.String("output", defaultOutputPath(), "CSV output file path")
	dry := flag.Bool("dry-run", false, "Do not write CSV, only print alerts")
	flag.Parse()

	if strings.TrimSpace(*filesArg) == "" {
		fmt.Println("Error: --files is required (comma-separated paths)")
		flag.Usage()
		os.Exit(2)
	}
	files := splitCSV(*filesArg)

	rs, err := rules.LoadRules(*rulePath)
	if err != nil {
		fmt.Println("Rules error:", err)
		os.Exit(1)
	}
	rep, err := reporter.NewCSVReporter(*output)
	if err != nil {
		fmt.Println("Reporter error:", err)
		os.Exit(1)
	}
	defer rep.Close()

	if *tail {
		ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
		defer stop()
		fmt.Println("Tail mode started. Press Ctrl+C to stop.")
		if err := analyzer.TailFiles(ctx, rs, files, rep, *dry); err != nil {
			fmt.Println("Tail error:", err)
			os.Exit(1)
		}
		return
	}
	if err := analyzer.AnalyzeFiles(rs, files, rep, *dry); err != nil {
		fmt.Println("Analyze error:", err)
		os.Exit(1)
	}
}

func runInteractive() {
	cfg := &AppConfig{
		RulesPath: "configs/rules.yml",
		OutputCSV: defaultOutputPath(),
		Files:     []string{},
	}
	reader := bufio.NewReader(os.Stdin)
	for {
		fmt.Println("===============================")
		fmt.Println("CLI Log Analiz & Uyarı Aracı (Go)")
		fmt.Println("1) Dosya ile Tek Seferlik Analiz")
		fmt.Println("2) Gerçek Zamanlı İzle (tail)")
		fmt.Println("3) Kuralları Göster / Yenile")
		fmt.Println("4) Rapor Üret (CSV)")
		fmt.Println("5) Ayarlar (log yolları, çıktı)")
		fmt.Println("6) Test Modu (sample logs)")
		fmt.Println("0) Çıkış")
		fmt.Print("Seçiminiz: ")
		choice, _ := reader.ReadString('\n')
		choice = strings.TrimSpace(choice)
		switch choice {
		case "1":
			cfg.Files = promptFiles(reader, cfg.Files)
			runAnalyzeOnce(cfg)
		case "2":
			cfg.Files = promptFiles(reader, cfg.Files)
			runTailMode(cfg)
		case "3":
			runShowRules(cfg)
		case "4":
			cfg.Files = promptFiles(reader, cfg.Files)
			runAnalyzeOnce(cfg)
		case "5":
			runSettings(reader, cfg)
		case "6":
			cfg.RulesPath = defaultIfEmpty(cfg.RulesPath, "configs/rules.yml")
			cfg.OutputCSV = defaultIfEmpty(cfg.OutputCSV, defaultOutputPath())
			cfg.Files = []string{"sample_logs/auth.log", "sample_logs/nginx_access.log"}
			runAnalyzeOnce(cfg)
		case "0":
			fmt.Println("Çıkılıyor...")
			return
		default:
			fmt.Println("Geçersiz seçim.")
		}
	}
}

func runAnalyzeOnce(cfg *AppConfig) {
	rs, err := rules.LoadRules(cfg.RulesPath)
	if err != nil {
		fmt.Println("Rules error:", err)
		return
	}
	rep, err := reporter.NewCSVReporter(cfg.OutputCSV)
	if err != nil {
		fmt.Println("Reporter error:", err)
		return
	}
	defer rep.Close()
	fmt.Println("Analiz başlıyor...")
	if err := analyzer.AnalyzeFiles(rs, cfg.Files, rep, cfg.DryRun); err != nil {
		fmt.Println("Analyze error:", err)
		return
	}
	fmt.Println("Analiz tamamlandı. Çıktı:", cfg.OutputCSV)
}

func runTailMode(cfg *AppConfig) {
	rs, err := rules.LoadRules(cfg.RulesPath)
	if err != nil {
		fmt.Println("Rules error:", err)
		return
	}
	rep, err := reporter.NewCSVReporter(cfg.OutputCSV)
	if err != nil {
		fmt.Println("Reporter error:", err)
		return
	}
	defer rep.Close()
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	fmt.Println("Tail modu başladı. Çıkmak için Ctrl+C.")
	if err := analyzer.TailFiles(ctx, rs, cfg.Files, rep, cfg.DryRun); err != nil {
		fmt.Println("Tail error:", err)
	}
}

func runShowRules(cfg *AppConfig) {
	rs, err := rules.LoadRules(cfg.RulesPath)
	if err != nil {
		fmt.Println("Rules error:", err)
		return
	}
	fmt.Println("Yüklü Kurallar:")
	for _, cr := range rs.Rules {
		fmt.Printf("- %s (%s) files=%v\n", cr.Rule.ID, strings.ToUpper(cr.Rule.Severity), cr.Rule.Files)
	}
}

func runSettings(reader *bufio.Reader, cfg *AppConfig) {
	fmt.Printf("Kurallar yolu [%s]: ", cfg.RulesPath)
	rp, _ := reader.ReadString('\n')
	rp = strings.TrimSpace(rp)
	if rp != "" {
		cfg.RulesPath = rp
	}
	fmt.Printf("CSV çıktı yolu [%s]: ", cfg.OutputCSV)
	op, _ := reader.ReadString('\n')
	op = strings.TrimSpace(op)
	if op != "" {
		cfg.OutputCSV = op
	}
	fmt.Printf("Dry-run (y/n) [%v]: ", cfg.DryRun)
	drv, _ := reader.ReadString('\n')
	drv = strings.TrimSpace(strings.ToLower(drv))
	if drv == "y" || drv == "evet" {
		cfg.DryRun = true
	} else if drv == "n" || drv == "hayir" || drv == "hayır" {
		cfg.DryRun = false
	}
}

func promptFiles(reader *bufio.Reader, current []string) []string {
	fmt.Printf("Log dosyaları (virgül ile) [%s]: ", strings.Join(current, ","))
	in, _ := reader.ReadString('\n')
	in = strings.TrimSpace(in)
	if in == "" {
		return current
	}
	parts := splitCSV(in)
	for i := range parts {
		parts[i] = filepath.Clean(parts[i])
	}
	return parts
}

func splitCSV(s string) []string {
	var out []string
	for _, p := range strings.Split(s, ",") {
		pp := strings.TrimSpace(p)
		if pp != "" {
			out = append(out, pp)
		}
	}
	return out
}

func defaultIfEmpty(v, def string) string {
	if strings.TrimSpace(v) == "" {
		return def
	}
	return v
}

func defaultOutputPath() string {
	// Prefer container mount when available
	if st, err := os.Stat("/output"); err == nil && st.IsDir() {
		return "/output/alerts.csv"
	}
	// Fallback to local relative directory
	return "output/alerts.csv"
}
