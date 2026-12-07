package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
)

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}
	switch os.Args[1] {
	case "check":
		if err := runChecks(); err != nil {
			fmt.Fprintln(os.Stderr, "checks failed:", err)
			os.Exit(1)
		}
		fmt.Println("color print checks passed")
	case "trial":
		fs := flag.NewFlagSet("trial", flag.ExitOnError)
		out := fs.String("out", "trial-out", "output directory")
		_ = fs.Parse(os.Args[2:])
		if err := writeTrial(*out); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	case "solve":
		fs := flag.NewFlagSet("solve", flag.ExitOnError)
		jobPath := fs.String("job", "", "job JSON path")
		out := fs.String("out", "solve-out", "output directory")
		_ = fs.Parse(os.Args[2:])
		if *jobPath == "" {
			fmt.Fprintln(os.Stderr, "solve 需要 -job")
			os.Exit(2)
		}
		if err := solveFile(*jobPath, *out); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	default:
		usage()
		os.Exit(2)
	}
}

func usage() {
	fmt.Fprintln(os.Stderr, "用法: colorprint <check|trial -out DIR|solve -job FILE -out DIR>")
}

func writeSolution(dir string, sol *Solution) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	fullPath := filepath.Join(dir, "uncropped.png")
	if err := os.WriteFile(fullPath, encodeFullPNG(sol.Raster), 0o644); err != nil {
		return err
	}
	rep := sol.report()
	rep.PNG["uncropped"] = "uncropped.png"
	if sol.HasCrop {
		cropPath := filepath.Join(dir, "crop.png")
		if err := os.WriteFile(cropPath, encodeCropPNG(sol.Raster, sol.Crop), 0o644); err != nil {
			return err
		}
		rep.PNG["crop"] = "crop.png"
	}
	raw, err := marshalReport(rep)
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(dir, "report.json"), raw, 0o644); err != nil {
		return err
	}
	return nil
}

func writeTrial(base string) error {
	for _, budget := range []int{0, 1, 2} {
		sol, err := Solve(newTrialJob(budget))
		if err != nil {
			return err
		}
		dir := filepath.Join(base, fmt.Sprintf("budget-%d", budget))
		if err := writeSolution(dir, sol); err != nil {
			return err
		}
		fmt.Printf("budget %d -> %s: tiles=%v cost=%d crop=%+v opaque=%d\n",
			budget, dir, sol.TileIDs, sol.Cost, sol.Crop, sol.validPixelCount())
	}
	// 同时保存预算 2 的完整逐像素证据，便于人工核对角点来源。
	sol, err := Solve(newTrialJob(2))
	if err != nil {
		return err
	}
	proofs := []*PixelProof{}
	for y := range sol.Raster.Proof {
		for x := range sol.Raster.Proof[y] {
			if sol.Raster.Valid[y][x] {
				proofs = append(proofs, sol.Raster.Proof[y][x])
			}
		}
	}
	raw, err := json.MarshalIndent(proofs, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(base, "budget-2", "pixel-proof.json"), raw, 0o644)
}

func solveFile(jobPath, out string) error {
	raw, err := os.ReadFile(jobPath)
	if err != nil {
		return err
	}
	var job Job
	if err := json.Unmarshal(raw, &job); err != nil {
		return err
	}
	sol, err := Solve(&job)
	if err != nil {
		return err
	}
	if err := writeSolution(out, sol); err != nil {
		return err
	}
	fmt.Printf("tiles=%v cost=%d crop=%+v opaque=%d -> %s\n",
		sol.TileIDs, sol.Cost, sol.Crop, sol.validPixelCount(), out)
	return nil
}
