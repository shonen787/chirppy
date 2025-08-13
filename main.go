package main 

import (
	"fmt"
	"net/http"
)

func main() {

	serveMux := http.NewServeMux()
	httpServer := http.Server{}
	httpServer.Handler = serveMux
	httpServer.Addr = ":8080"

  err := httpServer.ListenAndServe()
  if err != nil {
    fmt.Errorf("%v",err) 
    
  }
}
