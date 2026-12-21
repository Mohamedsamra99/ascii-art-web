package main 

import (
	"net/http"
	"log"
	"html/template"
)

func home(w http.ResponseWriter, r *http.Request){
	template,err:=template.ParseFiles("./ui/templates/index.tmpl.html")
	if err != nil{
		log.Print(err.Error())
		http.Error(w,"internal server error",http.StatusInternalServerError)
		return
	}
	err = template.Execute(w,nil)
	if err!=nil{
		log.Print(err.Error())
		http.Error(w,"internal server error",http.StatusInternalServerError)
	}
}

func main(){
	mux := http.NewServeMux()
	mux.HandleFunc("/",home)
	log.Print("starting server on :8000")
	err:=http.ListenAndServe(":8000",mux)
	log.Fatal(err)

}