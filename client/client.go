package main

import (
	"file-transfer/messages"
	"file-transfer/util"
	"fmt"
	"log"
	"net"
	"os"
	"strings"
	"time"
)

func put(msgHandler *messages.MessageHandler, fileName string) int {
	log.Println("Starting action: Put", fileName)
	info, err := os.Stat(fileName)
	if err != nil {
		return 1
	}

	if info.IsDir() {
		return 1
	}

	if sendReq := msgHandler.SendStorageRequest(fileName, uint64(info.Size())); sendReq != nil {
		return 1
	}

	if ok, _ := msgHandler.ReceiveResponse(); !ok {
		return 1
	}

	checksum := util.GetChecksumWithSend(msgHandler, fileName)
	if checksum == nil {
		return 1
	}

	log.Println("Sending checksum")
	if msgHandler.SendChecksumVerification(checksum) != nil {
		return 1
	}
	log.Println("Finished sending checksum")
	log.Println("Finishing action: Put", fileName)
	return 0
}

func get(msgHandler *messages.MessageHandler, fileName string) int {
	fmt.Println("Starting action: Get", fileName)

	if sendReq := msgHandler.SendRetrievalRequest(fileName); sendReq != nil {
		return 1
	}

	ok, _, fileSize := msgHandler.ReceiveRetrievalResponse()
	if !ok {
		return 1
	}

	file, err := os.OpenFile(fileName, os.O_CREATE|os.O_EXCL|os.O_RDWR, 0666)
	if err != nil {
		return 1
	}
	defer file.Close()

	checksum := util.GetCheckSumWithReceive(msgHandler, file, fileSize)

	serverCheck, _ := msgHandler.Receive()
	serverChecksum := serverCheck.GetChecksum().Checksum
	if serverChecksum == nil {
		return 1
	}

	if !util.VerifyChecksum(serverChecksum, checksum) {
		os.Remove(fileName)
		return 1
	}
	fmt.Println("Finishing action: Get", fileName)
	return 0
}

func main() {
	if len(os.Args) < 4 {
		fmt.Printf("Not enough arguments. Usage: %s server:port put|get file-name [download-dir]\n", os.Args[0])
		os.Exit(1)
	}

	host := os.Args[1]
	conn, err := net.Dial("tcp", host)
	if err != nil {
		log.Fatalln(err.Error())
	}
	msgHandler := messages.NewMessageHandler(conn)
	defer conn.Close()

	action := os.Args[2]

	if !strings.EqualFold(action, "put") && !strings.EqualFold(action, "get") {
		log.Fatalln("Action must be 'put' or 'get'")
	}

	file := os.Args[3]
	dir := "."
	if len(os.Args) >= 5 {
		dir = os.Args[4]
	}
	if err := os.Chdir(dir); err != nil {
		log.Fatalln(err)
	}

	start := time.Now()

	var status int
	if action == "put" {
		status = put(msgHandler, file)
	} else {
		status = get(msgHandler, file)
	}

	end := time.Now()
	fmt.Println("Completed action", action, "in", end.Sub(start).String())

	os.Exit(status)
}
