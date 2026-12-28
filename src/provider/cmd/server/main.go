// Command server 是量潮学习云的服务端入口。
package main

import (
	"log"
	"net/http"
	"os"

	"github.com/quanttide/qtcloud-learn-provider/internal/handler"
	"github.com/quanttide/qtcloud-learn-provider/internal/version"
)

func main() {
	addr := ":8080"
	if port := os.Getenv("PORT"); port != "" {
		addr = ":" + port
	}
	log.Printf("qtcloud-learn provider %s listening on %s", version.Version, addr)
	if err := http.ListenAndServe(addr, handler.CORS(newRouter())); err != nil {
		log.Fatal(err)
	}
}
