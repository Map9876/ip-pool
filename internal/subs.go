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

// GitHub 代理镜像（拉订阅时自动回退，避免直连被墙/限速）
var GitHubMirrors = []string{
	"https://gh-proxy.com/",
	"https://ghfast.top/",
	"https://ghproxy.net/",
	"https://mirror.ghproxy.com/",
}

// Proxy 是一个节点定义（保留原始 YAML 字段）
type Proxy struct {
	Name   string
	Type   string
	Server string
	Port   int
	Raw    map[string]interface{}
}

// fetchWithMirrors 先直连，失败则依次走 GitHub 镜像
func fetchWithMirrors(client *http.Client, url string) ([]byte, error) {
	// 1. 直连
	if data, err := httpGet(client, url); err == nil && len(data) > 100 {
		return data, nil
	}
	// 2. 走镜像
	for _, m := range GitHubMirrors {
		if data, err := httpGet(client, m+url); err == nil && len(data) > 100 {
			fmt.Printf("  (via mirror %s)\n", m)
			return data, nil
		}
	}
	return nil, fmt.Errorf("all mirrors failed")
}

func httpGet(client *http.Client, url string) ([]byte, error) {
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0")
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	return io.ReadAll(resp.Body)
}

// FetchSubs 拉取所有订阅到 subDir，返回成功/失败数
func FetchSubs(subDir string) (ok, fail int) {
	os.MkdirAll(subDir, 0755)
	client := &http.Client{Timeout: 40 * time.Second}
	for name, url := range Sources {
		data, err := fetchWithMirrors(client, url)
		if err != nil {
			fmt.Fprintf(os.Stderr, "FAIL %s: %v\n", name, err)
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
