package piscine

import (
	"net/http"
"piscine/asciiart"
)


func Result(w http.ResponseWriter, r *http.Request){
      if r.Method!=http.MethodPost{
		http.Error(w, "bad method", http.StatusMethodNotAllowed)
		return
	  }
	  err:=r.ParseForm()
	  if err!=nil{
		http.Error(w,"parisng form", http.StatusBadRequest)
		return
	  }
	  text:=r.FormValue("text")
	  font:=r.FormValue("font")
	  ascii:=asciiart.ApplyingFont(text,font)
	  data:=struct {
		Result string
	  }{
		Result: ascii,
	  }
	  err=templates.ExecuteTemplate(w,"result.html",data)
	  if err!=nil{
		http.Error(w,"Error",500)
		return
	  }
}