package internal

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"gopkg.in/yaml.v3"
)

// 已验证可用的 clash 订阅源（随上游每天更新）
var Sources = map[string]string{
	"ermaozi_clash.yml":        "https://raw.githubusercontent.com/ermaozi/get_subscribe/main/subscribe/clash.yml",
	"ripaojiedian_clash":       "https://raw.githubusercontent.com/ripaojiedian/freenode/main/clash",
	"peasoft_list.yml":         "https://raw.githubusercontent.com/peasoft/NoMoreWalls/master/list.yml",
	"chengaopan_list.yml":      "https://raw.githubusercontent.com/chengaopan/AutoMergePublicNodes/master/list.yml",
	"zhangkai_speednodes.yaml": "https://raw.githubusercontent.com/zhangkaiitugithub/passcro/main/speednodes.yaml",
	"anaer_clash.yaml":         "https://raw.githubusercontent.com/anaer/Sub/main/clash.yaml",
}

// Proxy 是一个节点定义（保留原始 YAML 字段）
type Proxy struct {
	Name   string
	Type   string
	Server string
	Port   int
	Raw    map[string]interface{}
}

// FetchSubs 拉取所有订阅到 subDir，返回成功/失败数
func FetchSubs(subDir string) (ok, fail int) {
	os.MkdirAll(subDir, 0755)
	client := &http.Client{Timeout: 30 * time.Second}
	for name, url := range Sources {
		req, _ := http.NewRequest("GET", url, nil)
		req.Header.Set("User-Agent", "Mozilla/5.0")
		resp, err := client.Do(req)
		if err != nil {
			fmt.Fprintf(os.Stderr, "FAIL %s: %v\n", name, err)
			fail++
			continue
		}
		data, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		if len(data) < 100 {
			fmt.Fprintf(os.Stderr, "FAIL %s: too small (%d)\n", name, len(data))
			fail++
			continue
		}
		os.WriteFile(filepath.Join(subDir, name), data, 0644)
		fmt.Printf("ok   %s %dB\n", name, len(data))
		ok++
	}
	return
}

// LoadProxies 从 subDir 的所有订阅里解析节点
func LoadProxies(subDir string) []Proxy {
	entries, _ := os.ReadDir(subDir)
	var out []Proxy
	seen := map[string]bool{}
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		data, err := os.ReadFile(filepath.Join(subDir, e.Name()))
		if err != nil {
			continue
		}
		var doc struct {
			Proxies []map[string]interface{} `yaml:"proxies"`
		}
		if err := yaml.Unmarshal(data, &doc); err != nil {
			continue
		}
		for _, p := range doc.Proxies {
			name, _ := p["name"].(string)
			typ, _ := p["type"].(string)
			server, _ := p["server"].(string)
			port := toInt(p["port"])
			key := fmt.Sprintf("%s|%s|%d", typ, server, port)
			if seen[key] {
				continue
			}
			seen[key] = true
			out = append(out, Proxy{Name: name, Type: typ, Server: server, Port: port, Raw: p})
		}
	}
	return out
}

func toInt(v interface{}) int {
	switch x := v.(type) {
	case int:
		return x
	case float64:
		return int(x)
	case string:
		var n int
		fmt.Sscanf(x, "%d", &n)
		return n
	}
	return 0
}
