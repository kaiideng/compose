package main

import (
	"fmt"
	"log"
	"net/http"
)

func main() {
	fmt.Println("Docker Compose Control Plane Backend")

	// 设置路由
	http.HandleFunc("/", homeHandler)
	http.HandleFunc("/api/v1/clusters", clustersHandler)
	http.HandleFunc("/api/v1/services", servicesHandler)

	// 启动服务器
	port := 8080
	fmt.Printf("Server starting on port %d...\n", port)
	log.Fatal(http.ListenAndServe(fmt.Sprintf(":%d", port), nil))
}

func homeHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "Docker Compose Control Plane API")
}

func clustersHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "{\"clusters\": []}")
}

func servicesHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "{\"services\": []}")
}
