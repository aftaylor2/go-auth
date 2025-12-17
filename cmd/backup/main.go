package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"time"

	"github.com/aftaylor2/go-auth/internal/config"
)

// ///////////////////////////////////////////////////////////////////////////
// Requires pg_dump to be installed and accessible in PATH
// MacOS PostgreSQL Client CLI Utils: brew install libpq
// Set PATH for libpq if needed:
// echo 'export PATH="/opt/homebrew/opt/libpq/bin:$PATH"' >> ~/.zshrc
// source ~/.zshrc
// ///////////////////////////////////////////////////////////////////////////
// Optional:
// MacOS PostgreSQL Server: brew install postgresql
// ///////////////////////////////////////////////////////////////////////////
func main() {
	var outputPath string
	var format string

	flag.StringVar(&outputPath, "output", "", "Output file path (default: backup_<timestamp>.sql)")
	flag.StringVar(&outputPath, "o", "", "Output file path (shorthand)")
	flag.StringVar(&format, "format", "plain", "Backup format: plain, custom, directory, tar")
	flag.StringVar(&format, "F", "plain", "Backup format (shorthand)")
	flag.Parse()

	cfg := config.Load()

	if outputPath == "" {
		timestamp := time.Now().Format("20060102_150405")
		ext := ".sql"
		if format == "custom" {
			ext = ".dump"
		} else if format == "tar" {
			ext = ".tar"
		} else if format == "directory" {
			ext = ""
		}
		outputPath = fmt.Sprintf("backup_%s%s", timestamp, ext)
	}

	absPath, err := filepath.Abs(outputPath)
	if err != nil {
		log.Fatalf("Failed to resolve output path: %v", err)
	}

	formatFlag := "p"
	switch format {
	case "custom":
		formatFlag = "c"
	case "directory":
		formatFlag = "d"
	case "tar":
		formatFlag = "t"
	case "plain":
		formatFlag = "p"
	default:
		log.Fatalf("Invalid format: %s (use: plain, custom, directory, tar)", format)
	}

	args := []string{
		"-h", cfg.DBHost,
		"-p", cfg.DBPort,
		"-U", cfg.DBUser,
		"-d", cfg.DBName,
		"-F", formatFlag,
		"-f", absPath,
		"--verbose",
	}

	cmd := exec.Command("pg_dump", args...)
	cmd.Env = append(os.Environ(), fmt.Sprintf("PGPASSWORD=%s", cfg.DBPassword))
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	log.Printf("Starting database backup...")
	log.Printf("Host: %s:%s", cfg.DBHost, cfg.DBPort)
	log.Printf("Database: %s", cfg.DBName)
	log.Printf("Output: %s", absPath)
	log.Printf("Format: %s", format)

	if err := cmd.Run(); err != nil {
		log.Fatalf("Backup failed: %v", err)
	}

	info, err := os.Stat(absPath)
	if err == nil {
		log.Printf("Backup complete: %s (%.2f MB)", absPath, float64(info.Size())/(1024*1024))
	} else {
		log.Printf("Backup complete: %s", absPath)
	}
}
