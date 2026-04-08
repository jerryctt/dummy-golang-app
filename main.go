package main
import (
    "fmt"
    "net/http"
)
func main() {
    http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
        fmt.Fprintf(w, "Hello ArgoCD! Current Version: v1.0.0") 
    })
    fmt.Println("Server starting at :8080...")
    http.ListenAndServe(":8080", nil)
}
