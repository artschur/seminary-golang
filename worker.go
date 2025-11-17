package apresentacao

import (
	"fmt"
	"log/slog"
	"os"
	"sync"
)

func ProcessFile(wg *sync.WaitGroup, jobs chan string, results chan *File, workerId int) {
	slog.Info("Worker iniciado", "workerId", workerId)
	for filePath := range jobs {
		file, err := processFile(filePath)
		if err != nil {
			fmt.Printf("Worker %d encontrou um erro ao processar o arquivo %s: %v\n", workerId, filePath, err)
		}
		slog.Info("Worker processou arquivo", "workerId", workerId, "filePath", filePath)
		results <- file
	}
	wg.Done()
}

func processFile(filePath string) (*File, error) {
	bytes, err := os.ReadFile(filePath)
	if err != nil {
		fmt.Printf("Erro ao ler o arquivo %v: %v\n", filePath, err)
		return nil, err
	}

	return &File{Path: filePath, Content: string(bytes)}, nil
}

func GetProcessedFiles(workers int, dir string) ([]*File, error) {
	filePaths, err := GetFilesPaths(dir)
	slog.Info("Obtidos caminhos dos arquivos", "count", len(*filePaths))
	if err != nil {
		return nil, err
	}

	jobs := make(chan string, len(*filePaths))
	results := make(chan *File, len(*filePaths))
	var wg sync.WaitGroup

	for id := range workers {
		wg.Add(1)
		go ProcessFile(&wg, jobs, results, id+1)
	}

	for _, file := range *filePaths {
		jobs <- file
	}
	close(jobs)

	wg.Wait()
	close(results)

	var files []*File
	for processedFile := range results {
		files = append(files, processedFile)
	}

	return files, nil
}
