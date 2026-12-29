package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/Map9876/ip-pool/internal"
)

const usage = `ippool —— 全自动代理池（单端口 17940，YAML 分组切换地区）

用法:
  ippool            一键全自动：拉订阅→建配置→启动→每10分钟刷新/失效自愈
  ippool TH         切换当前地区（TH/MY/ID/PH/SG/VN/TW/JP/HK/US）
  ippool status     查看状态
  ippool stop       停止
`

const (
	intervalMin  = 10 // 自动刷新间隔（分钟）
	maxPerRegion = 40 // 每个地区最多取多少个节点（防止测速过慢）
	selectGroup  = "PROXY"
)

func main() {
	if len(os.Args) < 2 {
		doAuto()
		return
	}
	arg := os.Args[1]
	switch strings.ToLower(arg) {
	case "stop":
		doStop()
	case "status":
		doStatus()
	case "help", "-h", "--help":
		fmt.Print(usage)
	default:
		// 单个参数 = 切换地区
		if r := findRegion(arg); r != nil {
			doSwitch(r.Name)
		} else {
			fmt.Print(usage)
		}
	}
}

func baseDir() string {
	if d := os.Getenv("IPPOOL_DIR"); d != "" {
		return d
	}
	exe, _ := os.Executable()
	return filepath.Dir(exe)
}

func subDir() string    { return filepath.Join(baseDir(), "subscriptions") }
func configPath() string { return filepath.Join(baseDir(), "config.yaml") }
func pidPath() string   { return filepath.Join(baseDir(), "ippool.pid") }
func regionPath() string { return filepath.Join(baseDir(), "current_region") }

func mihomoBin() string {
	if b := os.Getenv("MIHOMO_BIN"); b != "" {
		return b
	}
	for _, c := range []string{
		filepath.Join(baseDir(), "mihomo"),
		filepath.Join(baseDir(), "mihomo.exe"),
	} {
		if _, err := os.Stat(c); err == nil {
			return c
		}
	}
	return "mihomo"
}

func findRegion(name string) *internal.Region {
	for i := range internal.Regions {
		if strings.EqualFold(internal.Regions[i].Name, name) {
			return &internal.Regions[i]
		}
	}
	return nil
}

func intervalMinutes() int {
	if v := os.Getenv("IPPOOL_INTERVAL_MIN"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			return n
		}
	}
	return intervalMin
}

func logf(format string, a ...interface{}) {
	fmt.Printf("[%s] %s\n", time.Now().Format("15:04:05"), fmt.Sprintf(format, a...))
}

// ---------- 拉订阅 + 建配置 ----------

func fetchAndBuild() error {
	ok, fail := internal.FetchSubs(subDir())
	if ok == 0 {
		return fmt.Errorf("订阅全部失败(%d)", fail)
	}
	all := internal.LoadProxies(subDir())
	byRegion := map[string][]internal.Proxy{}
	total := 0
	for _, r := range internal.Regions {
		ps := internal.FilterRegion(r, all)
		if len(ps) > maxPerRegion {
			ps = ps[:maxPerRegion]
		}
		byRegion[r.Name] = ps
		total += len(ps)
	}
	if total == 0 {
		return fmt.Errorf("没有可用节点")
	}
	content, err := internal.BuildUnifiedConfig(byRegion)
	if err != nil {
		return err
	}
	if err := os.WriteFile(configPath(), []byte(content), 0644); err != nil {
		return err
	}
	return nil
}

// ---------- mihomo 进程 ----------

func startMihomo() bool {
	if isRunning() {
		return true
	}
	lf, _ := os.OpenFile(filepath.Join(baseDir(), "mihomo.log"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0644)
	cmd := exec.Command(mihomoBin(), "-d", baseDir(), "-f", configPath())
	cmd.Stdout = lf
	cmd.Stderr = lf
	if err := cmd.Start(); err != nil {
		logf("启动 mihomo 失败: %v", err)
		return false
	}
	os.WriteFile(pidPath(), []byte(strconv.Itoa(cmd.Process.Pid)), 0644)
	for i := 0; i < 15; i++ {
		time.Sleep(time.Second)
		if isRunning() {
			return true
		}
	}
	return false
}

func doStop() {
	b, err := os.ReadFile(pidPath())
	if err == nil {
		if pid, e := strconv.Atoi(strings.TrimSpace(string(b))); e == nil {
			if p, e2 := os.FindProcess(pid); e2 == nil {
				p.Kill()
			}
		}
	}
	exec.Command("pkill", "-f", "config.yaml").Run()
	os.Remove(pidPath())
	fmt.Println("已停止")
}

// ---------- 控制 API ----------

func isRunning() bool {
	_, err := http.Get(fmt.Sprintf("http://127.0.0.1:%d/version", internal.SingleCtrl))
	return err == nil
}

func getNow(group string) string {
	resp, err := http.Get(fmt.Sprintf("http://127.0.0.1:%d/proxies/%s", internal.SingleCtrl, group))
	if err != nil {
		return ""
	}
	defer resp.Body.Close()
	data, _ := io.ReadAll(resp.Body)
	var d struct {
		Now string `json:"now"`
	}
	json.Unmarshal(data, &d)
	return d.Now
}

func reloadConfig() bool {
	body := fmt.Sprintf(`{"path":%q}`, configPath())
	req, _ := http.NewRequest("PUT", fmt.Sprintf("http://127.0.0.1:%d/configs", internal.SingleCtrl),
		strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return false
	}
	resp.Body.Close()
	return resp.StatusCode < 300
}

func selectRegion(name string) bool {
	body := fmt.Sprintf(`{"name":%q}`, name)
	req, _ := http.NewRequest("PUT",
		fmt.Sprintf("http://127.0.0.1:%d/proxies/%s", internal.SingleCtrl, selectGroup),
		strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return false
	}
	resp.Body.Close()
	return resp.StatusCode < 300
}

func savedRegion() string {
	b, err := os.ReadFile(regionPath())
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(b))
}

func applySavedRegion() {
	name := savedRegion()
	if name == "" {
		return
	}
	if r := findRegion(name); r != nil {
		selectRegion(r.Name + "-AUTO")
	}
}

func doSwitch(region string) {
	if !isRunning() {
		fmt.Println("mihomo 未运行，先执行 ippool")
		return
	}
	if selectRegion(region + "-AUTO") {
		os.WriteFile(regionPath(), []byte(region), 0644)
		fmt.Printf("已切换到 %s（出口 http://127.0.0.1:%d）\n", region, internal.SinglePort)
	} else {
		fmt.Printf("切换 %s 失败（可能该地区没有节点）\n", region)
	}
}

// 用控制 API 测当前地区组是否可用
func regionAlive(region string) bool {
	group := region + "-AUTO"
	now := getNow(group)
	if now == "" {
		return false
	}
	u := fmt.Sprintf("http://127.0.0.1:%d/proxies/%s/delay?timeout=5000&url=%s",
		internal.SingleCtrl, url.PathEscape(now),
		url.QueryEscape("https://www.gstatic.com/generate_204"))
	c := &http.Client{Timeout: 8 * time.Second}
	resp, err := c.Get(u)
	if err != nil {
		return false
	}
	defer resp.Body.Close()
	return resp.StatusCode == 200
}

func deadRegions() []string {
	var mu sync.Mutex
	var dead []string
	var wg sync.WaitGroup
	for _, r := range internal.Regions {
		if getNow(r.Name+"-AUTO") == "" {
			continue // 这个地区本来就没节点（配置里没这个组）
		}
		wg.Add(1)
		go func(name string) {
			defer wg.Done()
			if !regionAlive(name) {
				mu.Lock()
				dead = append(dead, name)
				mu.Unlock()
			}
		}(r.Name)
	}
	wg.Wait()
	return dead
}

func doStatus() {
	if !isRunning() {
		fmt.Println("mihomo 未运行")
		return
	}
	fmt.Printf("端口: http://127.0.0.1:%d  当前地区组: %s\n", internal.SinglePort, getNow(selectGroup))
	type row struct {
		name  string
		now   string
		alive bool
	}
	var wg sync.WaitGroup
	rows := make([]row, len(internal.Regions))
	for i, r := range internal.Regions {
		wg.Add(1)
		go func(i int, name string) {
			defer wg.Done()
			now := getNow(name + "-AUTO")
			rows[i] = row{name: name, now: now, alive: now != "" && regionAlive(name)}
		}(i, r.Name)
	}
	wg.Wait()
	for _, rw := range rows {
		if rw.now == "" {
			continue
		}
		alive := "失效"
		if rw.alive {
			alive = "可用"
		}
		fmt.Printf("  %-3s %s  当前节点=%s\n", rw.name, alive, rw.now)
	}
}

// ---------- 全自动主循环 ----------

func doAuto() {
	// 1. 首次启动：没配置就先拉订阅建配置
	if _, err := os.Stat(configPath()); err != nil {
		logf("首次启动，拉取订阅...")
		for i := 0; i < 3; i++ {
			if err := fetchAndBuild(); err == nil {
				break
			} else {
				logf("拉取失败: %v，3秒后重试", err)
				time.Sleep(3 * time.Second)
			}
		}
	}
	if _, err := os.Stat(configPath()); err != nil {
		logf("无法生成配置，退出")
		return
	}
	// 2. 启动 mihomo
	if startMihomo() {
		logf("mihomo 已启动，代理端口 %d，控制端口 %d", internal.SinglePort, internal.SingleCtrl)
	} else {
		logf("mihomo 启动失败，查看 %s", filepath.Join(baseDir(), "mihomo.log"))
		return
	}
	// 3. 恢复上次选的地区（没选过就默认第一个有节点的地区）
	if savedRegion() != "" {
		applySavedRegion()
	} else {
		for _, r := range internal.Regions {
			if getNow(r.Name+"-AUTO") != "" {
				selectRegion(r.Name + "-AUTO")
				os.WriteFile(regionPath(), []byte(r.Name), 0644)
				break
			}
		}
	}
	interval := intervalMinutes()
	logf("全自动运行中：每 %d 分钟刷新订阅，地区失效自动重新拉取", interval)

	for {
		time.Sleep(time.Duration(intervalMinutes()) * time.Minute)

		if !isRunning() {
			logf("mihomo 挂了，重启...")
			if !startMihomo() {
				continue
			}
		}

		dead := deadRegions()
		if len(dead) > 0 {
			logf("地区失效: %v → 立即重新拉取订阅", dead)
			for attempt := 1; attempt <= 3; attempt++ {
				if err := fetchAndBuild(); err != nil {
					logf("第 %d 次拉取失败: %v", attempt, err)
					time.Sleep(5 * time.Second)
					continue
				}
				reloadConfig()
				applySavedRegion()
				time.Sleep(6 * time.Second)
				dead = deadRegions()
				if len(dead) == 0 {
					logf("已恢复全部地区")
					break
				}
				logf("第 %d 次拉取后仍失效: %v", attempt, dead)
				time.Sleep(5 * time.Second)
			}
		} else {
			// 定时刷新（拿最新订阅节点）
			if err := fetchAndBuild(); err == nil {
				reloadConfig()
				applySavedRegion()
				logf("定时刷新完成")
			} else {
				logf("定时刷新失败: %v（保留旧配置）", err)
			}
		}
	}
}
