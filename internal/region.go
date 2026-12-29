package internal

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"gopkg.in/yaml.v3"
)

// Region 定义：地区名 → 关键词 + 默认端口
type Region struct {
	Name    string
	Kws     []string
	Port    int
	Ctrl    int
	Regex   bool // 是否用正则兜底匹配
}

// 单端口设计：所有地区共用一个代理端口，靠 YAML 里的 PROXY 选择组切换地区
const (
	SinglePort = 17940
	SingleCtrl = 9140
)

// 地区表（地区名 → 关键词，用于从订阅节点名里筛选）
var Regions = []Region{
	{Name: "TH", Kws: []string{"泰国", "泰國", "thailand", "🇹🇭", "bangkok", "曼谷"}, Port: 17941, Ctrl: 9141},
	{Name: "MY", Kws: []string{"马来西亚", "馬來西亞", "malaysia", "🇲🇾", "kuala"}, Port: 17942, Ctrl: 9142},
	{Name: "ID", Kws: []string{"印尼", "印度尼西亚", "indonesia", "🇮🇩", "jakarta"}, Port: 17943, Ctrl: 9143},
	{Name: "PH", Kws: []string{"菲律宾", "菲律賓", "philippines", "🇵🇭", "manila"}, Port: 17944, Ctrl: 9144},
	{Name: "SG", Kws: []string{"新加坡", "singapore", "🇸🇬"}, Port: 17945, Ctrl: 9145},
	{Name: "VN", Kws: []string{"越南", "vietnam", "🇻🇳"}, Port: 17946, Ctrl: 9146},
	{Name: "TW", Kws: []string{"台湾", "台灣", "taiwan", "🇹🇼", "taipei", "台北"}, Port: 17947, Ctrl: 9147},
	{Name: "JP", Kws: []string{"日本", "japan", "🇯🇵", "tokyo", "東京", "osaka", "大阪"}, Port: 17948, Ctrl: 9148},
	{Name: "HK", Kws: []string{"香港", "hong kong", "🇭🇰"}, Port: 17949, Ctrl: 9149},
	{Name: "US", Kws: []string{"美国", "美國", "united states", "🇺🇸", "usa"}, Port: 17950, Ctrl: 9150},
}

// MatchRegion 判断节点名是否属于该地区
func MatchRegion(region Region, name string) bool {
	n := strings.ToLower(name)
	for _, kw := range region.Kws {
		if strings.Contains(n, kw) {
			return true
		}
	}
	// 正则兜底：独立的两字母地区码
	re := regexp.MustCompile(`(^|[\s_|/\-])` + strings.ToLower(region.Name) + `([\s_|/\-]|\d|$)`)
	return re.MatchString(n)
}

// FilterRegion 从全部节点里筛出某地区的（去重后重命名）
func FilterRegion(region Region, all []Proxy) []Proxy {
	var out []Proxy
	for _, p := range all {
		if !MatchRegion(region, p.Name) {
			continue
		}
		np := p
		np.Name = fmt.Sprintf("%s%02d", region.Name, len(out)+1)
		out = append(out, np)
	}
	return out
}

// BuildConfig 生成 mihomo 配置（固定出口名 + url-test 自动测速）
func BuildConfig(region Region, proxies []Proxy) (string, error) {
	if len(proxies) == 0 {
		return "", fmt.Errorf("no %s nodes", region.Name)
	}
	names := make([]string, len(proxies))
	rawProxies := make([]map[string]interface{}, len(proxies))
	for i, p := range proxies {
		names[i] = p.Name
		raw := map[string]interface{}{}
		for k, v := range p.Raw {
			raw[k] = v
		}
		raw["name"] = p.Name
		rawProxies[i] = raw
	}

	cfg := map[string]interface{}{
		"mixed-port":        region.Port,
		"allow-lan":         false,
		"mode":              "rule",
		"log-level":         "warning",
		"external-controller": fmt.Sprintf("127.0.0.1:%d", region.Ctrl),
		"dns": map[string]interface{}{
			"enable":        true,
			"enhanced-mode": "fake-ip",
			"nameserver":    []string{"8.8.8.8", "1.1.1.1"},
		},
		"proxies": rawProxies,
		"proxy-groups": []interface{}{
			map[string]interface{}{
				"name":     region.Name + "-AUTO",
				"type":     "url-test",
				"url":      "https://ipinfo.io/json",
				"interval": 60,
				"tolerance": 80,
				"lazy":     false,
				"proxies":  names,
			},
			map[string]interface{}{
				"name":    region.Name,
				"type":    "select",
				"proxies": append([]string{region.Name + "-AUTO"}, names...),
			},
		},
		"rules": []string{"MATCH," + region.Name},
	}

	data, err := yaml.Marshal(cfg)
	if err != nil {
		return "", err
	}
	return string(data), nil
}

// WriteConfig 写配置到文件
func WriteConfig(dir string, region Region, proxies []Proxy) (string, error) {
	content, err := BuildConfig(region, proxies)
	if err != nil {
		return "", err
	}
	path := filepath.Join(dir, fmt.Sprintf("config_%s.yaml", region.Name))
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		return "", err
	}
	return path, nil
}

// BuildUnifiedConfig 生成单端口 mihomo 配置：
// 所有地区节点都放进来，每个地区一个 url-test 组（XX-AUTO），
// 再由顶层选择组 PROXY 控制当前用哪个地区（等价 Clash GUI 里点按钮）。
func BuildUnifiedConfig(byRegion map[string][]Proxy) (string, error) {
	var rawProxies []map[string]interface{}
	var groups []interface{}
	var autoNames []string

	for _, r := range Regions {
		ps := byRegion[r.Name]
		if len(ps) == 0 {
			continue
		}
		names := make([]string, 0, len(ps))
		for _, p := range ps {
			raw := map[string]interface{}{}
			for k, v := range p.Raw {
				raw[k] = v
			}
			raw["name"] = p.Name
			rawProxies = append(rawProxies, raw)
			names = append(names, p.Name)
		}
		groups = append(groups, map[string]interface{}{
			"name":      r.Name + "-AUTO",
			"type":      "url-test",
			"url":       "https://www.gstatic.com/generate_204",
			"interval":  120,
			"tolerance": 80,
			"lazy":      false,
			"proxies":   names,
		})
		autoNames = append(autoNames, r.Name+"-AUTO")
	}
	if len(rawProxies) == 0 {
		return "", fmt.Errorf("no proxies for any region")
	}
	selectGroup := map[string]interface{}{
		"name":    "PROXY",
		"type":    "select",
		"proxies": append(append([]string{}, autoNames...), "DIRECT"),
	}
	groups = append([]interface{}{selectGroup}, groups...)

	cfg := map[string]interface{}{
		"mixed-port":          SinglePort,
		"allow-lan":           false,
		"mode":                "rule",
		"log-level":           "warning",
		"external-controller": fmt.Sprintf("127.0.0.1:%d", SingleCtrl),
		"dns": map[string]interface{}{
			"enable":        true,
			"enhanced-mode": "fake-ip",
			"nameserver":    []string{"8.8.8.8", "1.1.1.1"},
		},
		"proxies":     rawProxies,
		"proxy-groups": groups,
		"rules":       []string{"MATCH,PROXY"},
	}
	data, err := yaml.Marshal(cfg)
	if err != nil {
		return "", err
	}
	return string(data), nil
}
