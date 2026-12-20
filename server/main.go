package main 

import (
	"net/http"
	"log"
)

func home(w http.ResponseWriter, r *http.Request){
	w.Write([]byte("Hello from ascii art web"))
}

func main(){
	mux := http.NewServeMux()
	mux.HandleFunc("/",home)
	log.Print("starting server on :8000")
	err:=http.ListenAndServe(":8000",mux)
	log.Fatal(err)

}