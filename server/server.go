package main

import (
	"file-transfer/messages"
	"file-transfer/util"
	"fmt"
	"log"
	"net"
	"os"
	"syscall"
	"time"
)

func handleStorage(msgHandler *messages.MessageHandler, request *messages.StorageRequest) {
	log.Println("Starting to store:", request.FileName)
	dir, err := os.Getwd()
	if err != nil {
		msgHandler.SendResponse(false, err.Error())
		return
	}

	var check syscall.Statfs_t
	if err := syscall.Statfs(dir, &check); err != nil {
		msgHandler.SendResponse(false, err.Error())
		return
	}

	space := uint64(check.Bsize) * check.Bavail
	if request.Size > space {
		msgHandler.SendResponse(false, "Not enough space available on disk")
		return
	}
	log.Println("Enough space available on disk")

	file, err := os.OpenFile(request.FileName, os.O_CREATE|os.O_EXCL|os.O_RDWR, 0666)
	if err != nil {
		log.Println(err.Error())
		msgHandler.SendResponse(false, err.Error())
		return
	}
	defer file.Close()

	if err := msgHandler.SendResponse(true, "Send data"); err != nil {
		msgHandler.SendResponse(false, err.Error())
		return
	}

	checksum := util.GetCheckSumWithReceive(msgHandler, file, request.Size)

	clientCheck, _ := msgHandler.Receive()
	clientChecksum := clientCheck.GetChecksum().Checksum
	if clientChecksum == nil {
		return
	}

	if util.VerifyChecksum(checksum, clientChecksum) {
		log.Println("Successfully stored file.")
		msgHandler.SendResponse(true, "Successfully stored "+request.FileName)
	} else {
		log.Println("Failed to store", request.FileName, "due to invalid checksum")
		msgHandler.SendResponse(false, "Invalid checksum. Failed to store "+request.FileName)
		os.Remove(request.FileName)
	}
}

func handleRetrieval(msgHandler *messages.MessageHandler, request *messages.RetrievalRequest) {
	log.Println("Attempting to retrieve", request.FileName)
	info, err := os.Stat(request.FileName)
	if err != nil {
		msgHandler.SendRetrievalResponse(false, err.Error(), 0)
		log.Fatalln(err)
	}

	if err := msgHandler.SendRetrievalResponse(true, "Ready to send", uint64(info.Size())); err != nil {
		msgHandler.SendResponse(false, err.Error())
		return
	}

	log.Println("Sending checksum")
	checksum := util.GetChecksumWithSend(msgHandler, request.FileName)
	if err := msgHandler.SendChecksumVerification(checksum); err != nil {
		return
	}
	log.Println("Finished sending checksum")
}

func handleClient(msgHandler *messages.MessageHandler) {
	defer msgHandler.Close()

	for {
		wrapper, err := msgHandler.Receive()
		if err != nil {
			log.Println(err)
		}

		switch msg := wrapper.Msg.(type) {
		case *messages.Wrapper_StorageReq:
			start := time.Now()
			handleStorage(msgHandler, msg.StorageReq)
			end := time.Now()
			fmt.Println("Completed storing file in", end.Sub(start).String())
			continue
		case *messages.Wrapper_RetrievalReq:
			start := time.Now()
			handleRetrieval(msgHandler, msg.RetrievalReq)
			end := time.Now()
			fmt.Println("Completed retrieving file in", end.Sub(start).String())
			continue
		case nil:
			log.Println("Received an empty message, terminating client")
			return
		default:
			log.Printf("Unexpected message type: %T", msg)
		}
	}
}

func main() {
	if len(os.Args) < 2 {
		fmt.Printf("Not enough arguments. Usage: %s port [download-dir]\n", os.Args[0])
		os.Exit(1)
	}

	port := os.Args[1]
	listener, err := net.Listen("tcp", ":"+port)
	if err != nil {
		log.Fatalln(err.Error())
	}
	defer listener.Close()

	dir := "."
	if len(os.Args) >= 3 {
		dir = os.Args[2]
	}
	if err := os.Chdir(dir); err != nil {
		log.Fatalln(err)
	}

	fmt.Println("Port:", port)
	fmt.Println("Directory:", dir)
	for {
		if conn, err := listener.Accept(); err == nil {
			log.Println("Connection:", conn.RemoteAddr())
			handler := messages.NewMessageHandler(conn)
			go handleClient(handler)
		}
	}
}
