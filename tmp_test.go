package kama_chat_server

import (
	"fmt"
	"net/http"
	"testing"
)

type car struct {
	lunzi string
	engin int
}

type human struct {
	head  string
	body  string
	hands string
	feet  string
}

// 定义一个处理函数 (Handler function)
func helloHandler(w http.ResponseWriter, r *http.Request) {
	// 检查请求方法
	if r.Method != http.MethodGet {
		http.Error(w, "只支持 GET 请求", http.StatusMethodNotAllowed)
		return
	}
	// 写入响应体
	fmt.Fprintf(w, "Hello, Go 后端世界！你访问的路径是: %s", r.URL.Path)
}

func TestHttp(t *testing.T) {
	router := http.NewServeMux()
	router.HandleFunc("/hello", helloHandler)

}

// 一个简单的日志中间件
func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Printf("收到请求: %s %s\n", r.Method, r.URL.Path)

		// 调用下一个处理器（业务逻辑）
		next.ServeHTTP(w, r)

		fmt.Println("请求处理完毕")
	})
}

func produce(channel chan<- int) {
	for {
		channel <- 1
		fmt.Printf("producer 1\n")
	}
}

func consumer(channel <-chan int) {
	for {
		element, ok := <-channel
		if ok {
			fmt.Printf("consumer%d\n", element)
		} else {
			break
		}
	}
	for i := range channel {
		fmt.Printf("consumer%d\n", i)
	}
}
