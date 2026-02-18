package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path"
	"syscall"
	"time"
)

func main() {
	publicDir := http.Dir("./public")

	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/":
			fmt.Fprint(w, "Home Page")
		case "/about":
			fmt.Fprint(w, "About Us")
		default:
			serveStaticOrNotFound(w, r, publicDir)
		}
	})

	port := getPort()
	addr := "localhost:" + port
	server := &http.Server{
		Addr:    addr,
		Handler: mux,
	}

	go func() {
		log.Printf("server starting on http://%s", addr)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("server failed: %v", err)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	<-stop

	log.Println("server shutting down")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := server.Shutdown(ctx); err != nil {
		log.Printf("shutdown error: %v", err)
	}
}

func serveStaticOrNotFound(w http.ResponseWriter, r *http.Request, fs http.FileSystem) {
	cleanPath := path.Clean("/" + r.URL.Path)
	file, err := fs.Open(cleanPath)
	if err != nil {
		serveNotFound(w, r, fs)
		return
	}
	defer file.Close()

	info, err := file.Stat()
	if err != nil {
		serveNotFound(w, r, fs)
		return
	}
	if info.IsDir() {
		indexPath := path.Join(cleanPath, "index.html")
		indexFile, err := fs.Open(indexPath)
		if err != nil {
			serveNotFound(w, r, fs)
			return
		}
		indexFile.Close()
		cleanPath = indexPath
	}

	http.ServeFile(w, r, path.Join("./public", cleanPath))
}

func serveNotFound(w http.ResponseWriter, r *http.Request, fs http.FileSystem) {
	w.WriteHeader(http.StatusNotFound)
	if _, err := fs.Open("/404.html"); err == nil {
		http.ServeFile(w, r, "./public/404.html")
		return
	}
	fmt.Fprint(w, "404 Not Found")
}

func getPort() string {
	if port := os.Getenv("PORT"); port != "" {
		return port
	}
	return "8080"
}
