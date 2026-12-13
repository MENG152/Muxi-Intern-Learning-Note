package main

import (
	"encoding/json"
	"fmt"
	"log"
	"math/rand"
	"net/http"
	"sync"
	"time"
)

type User struct {
	ID       int    `json:"id"`
	Username string `json:"username"`
	Password string `json:"password"`
	Nickname string `json:"nickname"`
}

var (
	// 模拟数据库
	userDB   = make(map[string]User) //key: username, value: information
	userLock sync.RWMutex

	// 模拟 Session 存储
	sessionDB   = make(map[string]string) // key: session, value: username
	sessionLock sync.RWMutex
)

// 统一的返回 JSON 格式
func sendJSON(w http.ResponseWriter, statusCode int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(data)
}

// 鉴权中间件
func AuthMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		session := r.Header.Get("Authorization")
		if session == "" {
			sendJSON(w, http.StatusUnauthorized, map[string]string{"error": "缺少 Session"})
			return
		}

		sessionLock.RLock()
		username, exists := sessionDB[session]
		sessionLock.RUnlock()

		if !exists {
			sendJSON(w, http.StatusUnauthorized, map[string]string{"error": "Session 无效或已过期"})
			return
		}

		r.Header.Set("X-Username", username)
		next(w, r)
	}
}

// 注册
func RegisterHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		sendJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "仅支持 POST"})
		return
	}

	var newUser User

	if err := json.NewDecoder(r.Body).Decode(&newUser); err != nil {
		sendJSON(w, http.StatusBadRequest, map[string]string{"error": "请求格式错误"})
		return
	}

	userLock.Lock()
	defer userLock.Unlock()

	if _, exists := userDB[newUser.Username]; exists {
		sendJSON(w, http.StatusBadRequest, map[string]string{"error": "用户名已存在"})
		return
	}

	newUser.ID = rand.Intn(10000)
	userDB[newUser.Username] = newUser

	sendJSON(w, http.StatusOK, map[string]string{"message": "注册成功"})
}

// 登录
func LoginHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		sendJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "仅支持 POST"})
		return
	}

	var req User
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		sendJSON(w, http.StatusBadRequest, map[string]string{"error": "请求格式错误"})
		return
	}

	userLock.RLock()
	user, exists := userDB[req.Username]
	userLock.RUnlock()

	if !exists || user.Password != req.Password {
		sendJSON(w, http.StatusUnauthorized, map[string]string{"error": "用户名或密码错误"})
		return
	}

	session := fmt.Sprintf("session-%d-%d", user.ID, time.Now().Unix())
	sessionLock.Lock()
	sessionDB[session] = user.Username
	sessionLock.Unlock()

	sendJSON(w, http.StatusOK, map[string]string{
		"message": "登录成功",
		"session": session,
	})
}

// 获取用户信息（需鉴权）
func GetUserInfoHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		sendJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "仅支持 GET"})
		return
	}

	username := r.Header.Get("X-Username")

	userLock.RLock()
	user := userDB[username]
	userLock.RUnlock()

	user.Password = "******"
	sendJSON(w, http.StatusOK, user)
}

// 修改昵称（需鉴权）
func UpdateNicknameHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPut {
		sendJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "仅支持 PUT"})
		return
	}

	username := r.Header.Get("X-Username")
	var req struct {
		Nickname string `json:"nickname"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		sendJSON(w, http.StatusBadRequest, map[string]string{"error": "请求格式错误"})
		return
	}

	userLock.Lock()
	user := userDB[username]
	user.Nickname = req.Nickname
	userDB[username] = user
	userLock.Unlock()

	sendJSON(w, http.StatusOK, map[string]string{"message": "修改成功"})
}

// 修改密码（需校验旧密码）
func UpdatePasswordHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPut {
		sendJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "仅支持 PUT"})
		return
	}

	username := r.Header.Get("X-Username")

	var req struct {
		OldPassword string `json:"old_password"`
		NewPassword string `json:"new_password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		sendJSON(w, http.StatusBadRequest, map[string]string{"error": "请求格式错误"})
		return
	}

	if req.NewPassword == "" {
		sendJSON(w, http.StatusBadRequest, map[string]string{"error": "新密码不能为空"})
		return
	}

	userLock.Lock()
	defer userLock.Unlock()

	user, exists := userDB[username]
	if !exists {
		sendJSON(w, http.StatusNotFound, map[string]string{"error": "用户不存在"})
		return
	}

	if user.Password != req.OldPassword {
		sendJSON(w, http.StatusUnauthorized, map[string]string{"error": "旧密码错误，拒绝修改"})
		return
	}

	user.Password = req.NewPassword
	userDB[username] = user

	sendJSON(w, http.StatusOK, map[string]string{"message": "密码修改成功，请重新登录"})
}

func main() {
	http.HandleFunc("/api/register", RegisterHandler)
	http.HandleFunc("/api/login", LoginHandler)

	http.HandleFunc("/api/user/info", AuthMiddleware(GetUserInfoHandler))
	http.HandleFunc("/api/user/update-nickname", AuthMiddleware(UpdateNicknameHandler))
	http.HandleFunc("/api/user/update-password", AuthMiddleware(UpdatePasswordHandler))

	fmt.Println("Server is running on http://localhost:8080 ...")

	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Fatal("Server failed:", err)
	}
}
