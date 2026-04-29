package response

import (
	"fmt"
	"net"
	"strconv"
	"strings"

	"github.com/labstack/gommon/log"
)

type HTTPResponse struct{
	StatusCode int 
	StatusString string
	Headers map[string]string
	Body string
}

func (res *HTTPResponse) AddStatus(status int, statusString string){
  res.StatusCode = status
	res.StatusString = statusString
}

func (res *HTTPResponse) AddHeader(key string, value string){
	if res.Headers == nil{
		res.Headers = make(map[string]string,0)
	}
	res.Headers[key] = value
}

func (res *HTTPResponse) WriteData(data string){
	res.Body = data
}

func (res *HTTPResponse) Write(conn net.Conn){
	res.AddHeader("Content-Type","text/plain; charset=utf-8")
	res.AddHeader("Connection","close")
	res.AddHeader("Content-Length",strconv.Itoa(len(res.Body))) //always send content length prperly to allow request termination signal

	var sb strings.Builder

	_,err := sb.WriteString(fmt.Sprintf("%v %v %v \r\n","HTTP/1.1",res.StatusCode,res.StatusString))
	if err != nil{
		log.Error(err)
		return
	}
	for key,v := range res.Headers{
    sb.WriteString(fmt.Sprintf("%s: %s\r\n",key,v))
	}

	sb.WriteString("\r\n")
	sb.WriteString(res.Body)

	conn.Write([]byte(sb.String()))
}