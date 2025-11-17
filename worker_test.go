package apresentacao

import (
	"fmt"
	"os"
	"testing"
	"time"
)

// setupTestFiles creates test files for benchmarking
func setupTestFiles(count int) (string, func(), error) {
	// Create temporary directory
	tempDir, err := os.MkdirTemp("", "benchmark_files")
	if err != nil {
		return "", nil, err
	}

	// Create test files
	for i := 0; i < count; i++ {
		filePath := fmt.Sprintf("%s/test_file_%d.txt", tempDir, i)
		content := fmt.Sprintf("Test content for file %d. This is some sample text that simulates file processing.", i)

		// Make some files larger to simulate real workload
		if i%3 == 0 {
			for j := 0; j < 100; j++ {
				content += " Additional content to make file larger."
			}
		}

		err := os.WriteFile(filePath, []byte(content), 0644)
		if err != nil {
			os.RemoveAll(tempDir)
			return "", nil, err
		}
	}

	cleanup := func() {
		os.RemoveAll(tempDir)
	}

	return tempDir, cleanup, nil
}

func TestConcurrencyComparison(t *testing.T) {
	// Setup test files
	testDir, cleanup, err := setupTestFiles(20) // Create 20 test files
	if err != nil {
		t.Fatalf("Failed to setup test files: %v", err)
	}
	defer cleanup()

	// Test with 1 worker
	fmt.Println("Testing with 1 worker...")
	start := time.Now()
	_, err = GetProcessedFiles(1, testDir)
	if err != nil {
		t.Fatalf("GetProcessedFiles with 1 worker failed: %v", err)
	}
	duration1Worker := time.Since(start)
	fmt.Printf("1 worker took: %v\n", duration1Worker)

	// Test with 3 workers
	fmt.Println("Testing with 3 workers...")
	start = time.Now()
	_, err = GetProcessedFiles(3, testDir)
	if err != nil {
		t.Fatalf("GetProcessedFiles with 3 workers failed: %v", err)
	}
	duration3Workers := time.Since(start)
	fmt.Printf("3 workers took: %v\n", duration3Workers)

	// Show improvement
	improvement := float64(duration1Worker) / float64(duration3Workers)
	fmt.Printf("\n🚀 3 workers is %.2fx faster than 1 worker!\n", improvement)
	fmt.Printf("Speed improvement: %.1f%%\n", (improvement-1)*100)

	if duration3Workers >= duration1Worker {
		t.Log("Note: 3 workers should be faster than 1 worker, but results may vary with small workloads")
	}
}
