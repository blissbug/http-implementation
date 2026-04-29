package request

import (
	"bufio"
	"errors"
	"io"
	"net"
	"strconv"
	"strings"

	"github.com/labstack/gommon/log"
)

type HTTPRequest struct{
	Path string
	Method string 
	Headers map[string]string
	Body any
}


func HandleRequest(httpRequest *HTTPRequest, reader *bufio.Reader)(error){
	  var request string
		for{
      line,_, err := reader.ReadLine()

			if err == io.EOF {
				// client closed connection normally
				return err
			}

			if errors.Is(err, net.ErrClosed) {
				// connection already closed
				return err
			}

			if err != nil{
				log.Error(err)
				return err
			}

			stringLine := string(line)

			if stringLine == ""{
				break 
			}
		
    	request += stringLine+"\n"
		}

		//connection header to terminate request
		//parse headers first then ask for body if needed
    HTTPParser(request,httpRequest)

		contentValue,ok := httpRequest.Headers["Content-Length"]
    
		//no such header was found and hence return here
		if !ok {
			return nil
		}

		contentLength,err := strconv.Atoi(contentValue)

		if err != nil{
			log.Error("Invalid value for content-length. Expected int")
			return err
		}


		var body []byte
		//if has body read more after \n
		if ok {
			body = make([]byte,contentLength)
			_, err := io.ReadFull(reader,body)
      if err != nil{
				log.Error("Could not read body properly")
				return err
			}

		}

		httpRequest.Body = string(body)
		return err
	}
	

func HTTPParser(request string,httpRequest *HTTPRequest){
	requestData := strings.Split(request,"\n")
	//get method, url, http version 
	parsedData := strings.Split(requestData[0], " ")
	httpRequest.Method = parsedData[0]
	httpRequest.Path = parsedData[1]
  if len(requestData)<1{
		return
	}
	httpRequest.Headers = HeaderParser(requestData[1:])
}

func HeaderParser(request []string)map[string]string{
  headers := make(map[string]string,0)
	for _,v := range request{
		if v == ""{
			//ignore empty lines
			continue
		}
		index := strings.Index(v,":")
		if index == -1{
		  log.Error("Invalid value for headers. Expected :")
		  return headers
		}
		key := v[:index]
		value:= strings.TrimSpace(v[index+1:])
		headers[key] = value
	}
	return headers
}