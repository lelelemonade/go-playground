package httptest

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"testing"
)

func TestSapHttp(t *testing.T) {
	http.HandleFunc("/keepReading", handleBinaryData)
	fmt.Println("Server listening on :8080")
	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		fmt.Println("Error starting server:", err)
	}
}

func handleBinaryData(w http.ResponseWriter, r *http.Request) {
	// 检查是否支持全双工
	if flusher, ok := w.(http.Flusher); ok {
		w.Header().Set("Content-Type", "application/octet-stream")

		const bufferSize = 4096 // 每次读取 4KB
		buffer := make([]byte, bufferSize)

		// 在读取客户端数据的同时实时写入响应
		for {
			n, err := r.Body.Read(buffer)
			if n > 0 {
				// 将数据写入响应
				if _, writeErr := w.Write(buffer[:n]); writeErr != nil {
					log.Printf("Error writing response: %v", writeErr)
					break
				}
				// 刷新缓冲区，确保客户端接收到实时数据
				flusher.Flush()
			}

			if err != nil {
				if err == io.EOF {
					// 客户端数据读取完成
					break
				}
				// 读取数据出错
				log.Printf("Error reading request body: %v", err)
				http.Error(w, "Failed to process binary data", http.StatusInternalServerError)
				return
			}
		}
	} else {
		// 如果不支持流式操作，返回错误
		http.Error(w, "Streaming unsupported!", http.StatusInternalServerError)
	}
}