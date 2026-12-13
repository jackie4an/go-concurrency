package ch5

import (
	"bufio"
	"fmt"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"regexp"
	"sync"
)

type Work struct {
	file    string
	pattern *regexp.Regexp
	result  chan Result
}

type Result struct {
	file string
	line int
	text string
}

func RunWorkers(n int, root string, pattern *regexp.Regexp) {
	jobs := make(chan Work)
	var wg sync.WaitGroup
	for range n {
		wg.Go(func() {
			worker(jobs)
		})
	}
	allRes := make(chan chan Result)
	go func() {
		defer close(allRes)
		filepath.Walk(root, func(path string, info fs.FileInfo, err error) error {
			if err != nil {
				return err
			}
			if !info.IsDir() {
				ch := make(chan Result)
				jobs <- Work{file: path, pattern: pattern, result: ch}
				allRes <- ch
			}
			return nil
		})
	}()
	for resCh := range allRes {
		for res := range resCh {
			fmt.Printf("%s #%d: %s\n", res.file, res.line, res.text)
		}
	}
	close(jobs)
	wg.Wait()
}

func worker(jobs <-chan Work) {
	for work := range jobs {
		f, err := os.Open(work.file)
		if err != nil {
			log.Println(err)
			continue
		}
		scn := bufio.NewScanner(f)
		line := 1
		for scn.Scan() {
			res := work.pattern.Find(scn.Bytes())
			if len(res) > 0 {
				work.result <- Result{
					file: work.file,
					line: line,
					text: string(res),
				}
			}
			line++
		}
		f.Close()
		if err := scn.Err(); err != nil {
			log.Println(err)
		}
		close(work.result)
	}
}
