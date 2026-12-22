package cefsyslog

import (
	"fmt"
	"log"
	"net"
)

func Send(proto string, server string, message string) (resp bool) {
	// Send to Syslog (UDP or TCP)
	// Server is a string in the form of "host:port"
	syslog, _ := net.Dial(proto, server)
	_, err := fmt.Fprint(syslog, message)
	if err != nil {
		log.Fatal(err)
	}
	defer syslog.Close()
	return
}
