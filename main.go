package main

import (
	"bufio"
	"fmt"
	"net"

	"github.com/labstack/gommon/log"
	"http-implementation.com/request"
	"http-implementation.com/response"
	"http-implementation.com/routes"
)

func main() {
	fmt.Println("server started")
  
	//bind to a port
	server,err:=net.Listen("tcp", ":8080")

	if err != nil{
		log.Error(err)
	}

	defer server.Close()

	routes.AddRoute("/",HandleBasicRequest)

	for {
			conn,err := server.Accept() //accepts new connections
			if err != nil{
				log.Error(err)
				return
			}	
			go handleConnection(conn) //handle multiple connections at once
	}
}

func handleConnection(conn net.Conn){
	defer conn.Close()
  reader := bufio.NewReader(conn)
	for{
		//keep reading until /n is hit
		httpRequest := new(request.HTTPRequest)
	  httpResponse := new(response.HTTPResponse)

		err := request.HandleRequest(httpRequest, reader)

		if err != nil{
			break
		}

		routes.ParseRoute(httpRequest.Path,*httpRequest,httpResponse)
		httpResponse.Write(conn)
	}
}

func HandleBasicRequest(httpRequest request.HTTPRequest, httpResponse *response.HTTPResponse){
	httpResponse.AddStatus(200,"OK")
	httpResponse.WriteData("pong!!!")
	httpResponse.StatusString = "OK"
}