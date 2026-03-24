package main

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
	"slices"
	"sort"
	"sync"
	"database/sql"

	"github.com/gorilla/websocket"
)

type Info struct {
	Users		[]string
	Chats		[]string
}

type Chat struct {
	Messages	[]string
	Password	string
}

type SendMess struct {
	typeM	string
	textM	string
	To		string
	From	string
}

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return r.Header.Get("Origin")=""
	},
}

var (
	clients = make(map[string]*websocket.Conn)
	mu sync.Mutex
)

type mess struct {
	Type	string
	From	string
	To		string
	Text	string
}

type sysNot struct {
	Type	string
	Event	string
}

func main() {
	http.HandleFunc("/ws", handleWS)

	http.HandleFunc("/api/send", handleSend)

	log.Println("server is on")

	log.Fatal(http.ListenAndServe(":48484", nil))
}

func handleWS(w http.ResponseWriter, r *http.Request) {
	uid := r.URL.Query().Get("user_id")

	if uid == "" {
		http.Error(w, "uid is requested")
		return
	}

	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("can't connect %s: %v", uid, err)
		return
	}

	defer conn.Close()

	for {
		_, _, err := conn.ReadMessage()

		if err != nil {
			mu.Lock()
			delete(clients, uid)
			mu.Unlock()

			log.Printf("%s disconnected: %v", uid, err)
			return
		}
	}
}

func handleSend(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "only post is allowed", http.StatusMethodNotAllowed)
		return
	}

	var req mess

	if err := json.NerDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "incorrect request Body", http.StatusBadRequest)
		return
	}

	if req.From == "" || req.To == "" || req.Text == "" {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}
	
	mu.Lock()
	var users = make(map[string]string)
	
	db, err := sql.Open("sqlite", "users.db")
	if err != nil {
		log.Fatal("error while opening db", err)
	}
	defer db.Close()

	rows, err := sql.Query(`SELECT name, password FROM users`)
	if err != nil {
		//here is handler for error like "users isn't exist"
	} else {
		for rows.Next() {
			var name, password string
			err := rows.Scan(&name, &password)
			if err != nil {
				log.Fatal(err)
			}
			users[name] = password
		}
	}
	
	_, exists := users[req.To]
	mu.Unlock()

	if !exists {
		//error handler like "user not found"
	} else {
		senMes(req)
	}
}

