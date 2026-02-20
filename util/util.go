package util

import (
	"crypto/sha256"
	"file-transfer/messages"
	"io"
	"log"
	"os"
	"reflect"
)

func VerifyChecksum(serverCheck []byte, clientCheck []byte) bool {
	log.Printf("Server checksum: %x\n", serverCheck)
	log.Printf("Client checksum: %x\n", clientCheck)
	if reflect.DeepEqual(clientCheck, serverCheck) {
		log.Println("Checksums match")
		return true
	} else {
		log.Println("Checksums DO NOT match")
		return false
	}
}

func GetChecksumWithSend(msgHandler *messages.MessageHandler, fileName string) []byte {
	log.Println("Starting message sending and checksum")
	file, err := os.Open(fileName)
	if err != nil {
		return nil
	}
	defer file.Close()

	hash := sha256.New()
	writer := io.MultiWriter(msgHandler, hash)
	if _, err := io.Copy(writer, file); err != nil {
		return nil
	}

	checksum := hash.Sum(nil)
	log.Println("Finishing message sending and checksum")
	return checksum
}

func GetCheckSumWithReceive(msgHandler *messages.MessageHandler, file *os.File, fileSize uint64) []byte {
	log.Println("Starting message receiving and checksum")
	hash := sha256.New()
	reader := io.TeeReader(msgHandler, hash)
	if _, err := io.CopyN(file, reader, int64(fileSize)); err != nil {
		return nil
	}

	checksum := hash.Sum(nil)
	log.Println("Finishing message receiving and checksum")
	return checksum
}
