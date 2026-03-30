package main

import (
	"crypto/tls"
	"fmt"
	"io"
	"os"
)

func main() {
	cert, err := tls.LoadX509KeyPair("cert.pem", "key.pem")
	if err != nil {
		fmt.Printf("[-] Error: No se encontraron los certificados (cert.pem/key.pem): %v\n", err)
		return
	}

	config := &tls.Config{Certificates: []tls.Certificate{cert}}

	listener, err := tls.Listen("tcp", ":4444", config)
	if err != nil {
		fmt.Printf("[-] No se pudo abrir el puerto 4444: %v\n", err)
		return
	}
	fmt.Println("[*] Listener TLS Pro esperando en el puerto 4444...")

	conn, err := listener.Accept()
	if err != nil {
		fmt.Printf("[-] Error al aceptar la conexión: %v\n", err)
		return
	}
	fmt.Println("[+] ¡Conexión cifrada establecida!")

	go io.Copy(os.Stdout, conn) 
	io.Copy(conn, os.Stdin)    

	fmt.Println("\n[*] Sesión finalizada.")
}