package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

var nonWordRegex = regexp.MustCompile(`[^a-zA-Z0-9']`)

type FileStats struct {
	FileName     string
	CharCount    int
	WordCount    int
	LineCount    int
	LongestLen   int
	LongestLine  int
	WordFreq     map[string]int
}

type WordCount struct {
	Word  string
	Count int
}

func main() {
	filePath := flag.String("file", "", "要统计的文本文件路径")
	dirPath := flag.String("dir", "", "要扫描的目录路径（统计所有.txt文件）")
	flag.Parse()

	if *filePath == "" && *dirPath == "" {
		fmt.Println("错误：必须指定 --file 或 --dir 参数")
		flag.Usage()
		os.Exit(1)
	}

	if *filePath != "" && *dirPath != "" {
		fmt.Println("错误：--file 和 --dir 不能同时使用")
		os.Exit(1)
	}

	var allStats []FileStats
	var err error

	if *filePath != "" {
		stats, err := processFile(*filePath)
		if err != nil {
			fmt.Printf("处理文件失败: %v\n", err)
			os.Exit(1)
		}
		allStats = append(allStats, stats)
		printStats(allStats, false)
	} else {
		allStats, err = processDir(*dirPath)
		if err != nil {
			fmt.Printf("处理目录失败: %v\n", err)
			os.Exit(1)
		}
		if len(allStats) == 0 {
			fmt.Println("目录下没有找到 .txt 文件")
			os.Exit(0)
		}
		printStats(allStats, true)
	}
}

func processFile(path string) (FileStats, error) {
	file, err := os.Open(path)
	if err != nil {
		return FileStats{}, fmt.Errorf("打开文件失败: %w", err)
	}
	defer file.Close()

	stats := FileStats{
		FileName: path,
		WordFreq: make(map[string]int),
	}

	scanner := bufio.NewScanner(file)
	lineNum := 0

	for scanner.Scan() {
		lineNum++
		line := scanner.Text()

		stats.CharCount += len(line)
		stats.LineCount++

		lineLen := len(line)
		if lineLen > stats.LongestLen {
			stats.LongestLen = lineLen
			stats.LongestLine = lineNum
		}

		cleanedLine := nonWordRegex.ReplaceAllString(line, " ")
		rawWords := strings.Split(cleanedLine, " ")
		words := make([]string, 0, len(rawWords))
		for _, w := range rawWords {
			if w != "" {
				words = append(words, w)
			}
		}
		stats.WordCount += len(words)

		for _, word := range words {
			trimmed := strings.Trim(word, "'")
			if trimmed == "" {
				continue
			}
			lowerWord := strings.ToLower(trimmed)
			stats.WordFreq[lowerWord]++
		}
	}

	if err := scanner.Err(); err != nil {
		return FileStats{}, fmt.Errorf("读取文件失败: %w", err)
	}

	return stats, nil
}

func processDir(dir string) ([]FileStats, error) {
	var allStats []FileStats

	err := filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		if !info.IsDir() && strings.ToLower(filepath.Ext(path)) == ".txt" {
			stats, err := processFile(path)
			if err != nil {
				fmt.Printf("警告: 处理文件 %s 失败: %v\n", path, err)
				return nil
			}
			allStats = append(allStats, stats)
		}

		return nil
	})

	if err != nil {
		return nil, fmt.Errorf("遍历目录失败: %w", err)
	}

	return allStats, nil
}

func printStats(allStats []FileStats, isDir bool) {
	if isDir {
		fmt.Printf("共处理 %d 个 .txt 文件\n\n", len(allStats))
		for _, stats := range allStats {
			fmt.Printf("文件: %s\n", stats.FileName)
			fmt.Printf("  字符数: %d\n", stats.CharCount)
			fmt.Printf("  单词数: %d\n", stats.WordCount)
			fmt.Printf("  行数: %d\n", stats.LineCount)
			fmt.Printf("  最长行: 第 %d 行，长度 %d\n", stats.LongestLine, stats.LongestLen)
			fmt.Println()
		}
	}

	merged := mergeStats(allStats)

	fmt.Println("========== 统计结果 ==========")
	fmt.Printf("总字符数: %d\n", merged.CharCount)
	fmt.Printf("总单词数: %d\n", merged.WordCount)
	fmt.Printf("总行数: %d\n", merged.LineCount)
	fmt.Printf("最长行: 第 %d 行，长度 %d\n", merged.LongestLine, merged.LongestLen)
	fmt.Println()

	topWords := getTopWords(merged.WordFreq, 10)
	fmt.Println("出现频率最高的 10 个单词:")
	for i, wc := range topWords {
		fmt.Printf("  %2d. %-15s %d 次\n", i+1, wc.Word, wc.Count)
	}
}

func mergeStats(allStats []FileStats) FileStats {
	merged := FileStats{
		WordFreq: make(map[string]int),
	}

	globalLineOffset := 0

	for _, stats := range allStats {
		merged.CharCount += stats.CharCount
		merged.WordCount += stats.WordCount
		merged.LineCount += stats.LineCount

		if stats.LongestLen > merged.LongestLen {
			merged.LongestLen = stats.LongestLen
			merged.LongestLine = globalLineOffset + stats.LongestLine
		}

		for word, count := range stats.WordFreq {
			merged.WordFreq[word] += count
		}

		globalLineOffset += stats.LineCount
	}

	return merged
}

func getTopWords(wordFreq map[string]int, topN int) []WordCount {
	wcList := make([]WordCount, 0, len(wordFreq))
	for word, count := range wordFreq {
		wcList = append(wcList, WordCount{Word: word, Count: count})
	}

	sort.Slice(wcList, func(i, j int) bool {
		if wcList[i].Count != wcList[j].Count {
			return wcList[i].Count > wcList[j].Count
		}
		return wcList[i].Word < wcList[j].Word
	})

	if len(wcList) > topN {
		return wcList[:topN]
	}
	return wcList
}
