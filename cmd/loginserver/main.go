package main

import (
	"flag"
	"log"
	"net"
	"strings"

	"olafgo/internal/session"
)

// effectiveChannelListen：off/none/false 關閉；auto 等同 :7575；否則為監聽位址（例 :7575）。
func effectiveChannelListen(flagVal string) string {
	v := strings.TrimSpace(strings.ToLower(flagVal))
	if v == "" || v == "off" || v == "none" || v == "false" {
		return ""
	}
	if v == "auto" {
		return ":7575"
	}
	return strings.TrimSpace(flagVal)
}

func main() {
	addr := flag.String("listen", ":8484", "TCP listen address")
	fixedIV := flag.Bool("fixed-iv", true, "使用與 149 Use_Fixed_IV 相同的 IV（否則每次隨機）")
	channelListen := flag.String("channel-listen", "auto", "頻道連線：auto=:7575；off=關閉")
	channelHost := flag.String("channel-host", "127.0.0.1", "SERVER_IP 內嵌之 IPv4（客戶端須能連到）")
	channelPort := flag.Int("channel-port", 7575, "頻道埠，須與 channel-listen 一致")
	flag.Parse()

	session.SetChannelAdvertise(*channelHost, *channelPort)

	cl := effectiveChannelListen(*channelListen)
	if cl != "" {
		lnCh, err := net.Listen("tcp", cl)
		if err != nil {
			log.Fatalf("channel listen: %v", err)
		}
		log.Printf("channel listener on %s (MVP 進圖已啟用)", lnCh.Addr())
		go func() {
			for {
				c, err := lnCh.Accept()
				if err != nil {
					log.Printf("channel accept: %v", err)
					continue
				}
				go session.HandleChannelConn(c, *fixedIV)
			}
		}()
	}

	ln, err := net.Listen("tcp", *addr)
	if err != nil {
		log.Fatalf("listen: %v", err)
	}
	log.Printf("login server on %s (fixed-iv=%v) channel=%q advertise=%s:%d", ln.Addr(), *fixedIV, strings.TrimSpace(*channelListen), *channelHost, *channelPort)

	for {
		conn, err := ln.Accept()
		if err != nil {
			log.Printf("accept: %v", err)
			continue
		}
		go func(c net.Conn) {
			session.HandleLoginConn(c, *fixedIV)
		}(conn)
	}
}
