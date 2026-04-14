package main // 声明这是一个可执行程序的 main 包

import (
	"fmt"
	"net/http" // 提供 HTTP 服务器功能
	"sync"
	"time"
)

type Counter struct {
	value int
	mu    sync.Mutex
}

func (c *Counter) Inc() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.value++
	return c.value
}

// 获取当前值
func (c *Counter) Value() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.value
}

// 在 main 中创建实例
var globalCounter = &Counter{}

// / 处理函数，当有人访问网站时调用这个函数
// / # 参数
// / w http.ResponseWriter：一个接口，代表服务器向客户端发送响应的“写入器”。可以通过它设置响应头、状态码，并写入响应体
// / r *http.Request：一个结构体指针，包含了客户端发来的请求的所有信息，如请求方法（GET/POST）、URL 路径、请求头、请求体等。
func helloHandler(w http.ResponseWriter, r *http.Request) {
	// w 是写给浏览器的响应对象
	// r 是浏览器发来的请求对象（这里没用到）
	// w、r 都是 Go 的 HTTP 服务器在收到请求后自动填充的
	// fmt.Println("请求路径:", r.URL.Path)

	count := globalCounter.Inc()

	fmt.Fprintf(w, "Hello, 这是你的第 %d 次访问！", count)
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK) // 设置 HTTP 状态码为 200 OK
	fmt.Fprintf(w, "OK")
}

func faviconHandler(w http.ResponseWriter, r *http.Request) {
	// 返回 204 表示成功但无内容，浏览器不会显示错误
	w.WriteHeader(http.StatusNoContent)
}

// 返回纯数字的计数器值
func countHandler(w http.ResponseWriter, r *http.Request) {
	count := globalCounter.Value()

	fmt.Fprintf(w, "%d", count)
}

// / 日志中间件
// / # 参数
// / next http.HandlerFunc：一个函数类型，代表下一个要调用的处理函数
// / # 返回值
// / http.HandlerFunc：一个函数类型，代表一个 HTTP 处理函数
func loggingMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next(w, r)
		fmt.Printf("%s %s %v\n", r.Method, r.URL.Path, time.Since(start))
	}
}

func main() {
	// 告诉服务器：当有人访问根路径"/"时，使用helloHandler函数来处理
	// http.HandleFunc 的作用是：将一个普通函数转换为 http.Handler 接口并注册到路由。它内部会自动处理类型转换
	// 任何具有 func(http.ResponseWriter, *http.Request) 签名的函数都可以被当作 http.HandlerFunc 类型使用
	http.HandleFunc("/", loggingMiddleware(helloHandler))
	http.HandleFunc("/health", loggingMiddleware(healthHandler))
	http.HandleFunc("/favicon.ico", loggingMiddleware(faviconHandler)) // 专门处理图标请求
	http.HandleFunc("/count", loggingMiddleware(countHandler))

	fmt.Println("Server starting at http://localhost:8080")

	// 启动服务器，监听8080端口
	http.ListenAndServe(":8080", nil) // 第二个参数 nil 表示使用默认的路由器（即上面注册的 HandleFunc）
}
