package bootstrap

import (
	"encoding/json"
	"github.com/aoaostar/mooc/pkg/config"
	"github.com/sirupsen/logrus"
	"io"
	"net/http"
	"os"
)

// ConfigRequest 配置修改请求
type ConfigRequest struct {
	Server string       `json:"server"`
	Limit  int          `json:"limit"`
	Users  []config.User `json:"users"`
}

// ConfigResponse 配置响应
type ConfigResponse struct {
	Success bool        `json:"success"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

// InitWebConfig 初始化配置管理 Web 界面
func InitWebConfig() {
	// 配置页面
	http.HandleFunc("/config", func(w http.ResponseWriter, r *http.Request) {
		file, err := os.Open("./view/config.html")
		if err != nil {
			http.Error(w, "Config page not found", http.StatusNotFound)
			return
		}
		defer file.Close()
		
		content, err := io.ReadAll(file)
		if err != nil {
			http.Error(w, "Error reading config page", http.StatusInternalServerError)
			return
		}
		
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write(content)
	})

	// 获取配置 API
	http.HandleFunc("/api/config", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Access-Control-Allow-Origin", "*")
		
		if r.Method == "GET" {
			// 返回当前配置
			response := ConfigResponse{
				Success: true,
				Message: "获取配置成功",
				Data: config.Conf,
			}
			json.NewEncoder(w).Encode(response)
		} else if r.Method == "POST" {
			// 保存新配置
			var req ConfigRequest
			if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
				response := ConfigResponse{
					Success: false,
					Message: "解析配置失败: " + err.Error(),
				}
				json.NewEncoder(w).Encode(response)
				return
			}

			// 更新配置
			config.Conf.Global.Server = req.Server
			config.Conf.Global.Limit = req.Limit
			config.Conf.Users = req.Users

			// 保存到文件
			if err := saveConfigToFile(); err != nil {
				response := ConfigResponse{
					Success: false,
					Message: "保存配置失败: " + err.Error(),
				}
				json.NewEncoder(w).Encode(response)
				return
			}

			response := ConfigResponse{
				Success: true,
				Message: "配置已保存",
			}
			json.NewEncoder(w).Encode(response)
		}
	})

	logrus.Infof("配置管理界面已启动: http://localhost%s/config", config.Conf.Global.Server)
}

// saveConfigToFile 保存配置到文件
func saveConfigToFile() error {
	data, err := json.MarshalIndent(config.Conf, "", " ")
	if err != nil {
		return err
	}

	// 备份原配置
	if _, err := os.Stat("config.json"); err == nil {
		os.Rename("config.json", "config.json.bak")
	}

	// 写入新配置
	return os.WriteFile("config.json", data, 0644)
}
