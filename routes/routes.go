package routes

import (
	"http-implementation.com/request"
	"http-implementation.com/response"
)

type HandleFunc func(request.HTTPRequest,*response.HTTPResponse)

var Routes = make(map[string]HandleFunc,0)

func AddRoute(url string,handlerFunc func(request.HTTPRequest,*response.HTTPResponse)){
	Routes[url] = handlerFunc
}

func ParseRoute(url string,httpRequest request.HTTPRequest, httpResponse *response.HTTPResponse){
	if handler,ok:=Routes[url];ok{
		handler(httpRequest,httpResponse)
		return
	}	
	httpResponse.StatusCode = 400
	httpResponse.StatusString = "Bad Request"
}