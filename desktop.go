package main

import (
	"context"
	"embed"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"

	"pansou/api"
	"pansou/config"
	"pansou/plugin"
	"pansou/service"
	"pansou/util"
)

//go:embed index.html
var webFS embed.FS

// fullPluginList 内置的资源站插件清单——与上游 main.go 空导入的插件全集保持同步，
// 对用户内化，不在设置界面暴露。插件是编译期注册的内部代号，固定启用全集。
const fullPluginList = "488run,5266ys,aipan,btbtlb,buerchen,cldi,clmao,clxiong,cyg,diduan,djgou,duanjuw,duoduo,dy4k,dygang,dyyj,dyyjpro,erxiaopan,feikuai,gaoqing888,gying,haitunsou,hdmoli,hjzhencai,huban,hunhepan,ikantv,jsnoteclub,jutoushe,kkv,kpkuang,labi,leso,libvio,lingjisp,lou1,meitizy,melost,miosou,muou,nsgame,nyaa,ouge,pan365,panlian,pansearch,qiwei,qqpd,quark4k,quarkres,quarksoo,quarktv,rrbt,shandian,sopanya,sousou,susu,thepiratebay,ting77,u3c3,wanou,weibo,woniu,xb6v,xdpan,xiaokupan,xiaoyu,xiaozhang,yingso,yulinshufa,yunso,yunsou,zhizhen,zlxapp,zxzj"

// 默认配置（首次运行写入 config.json，保证开箱即用）。仅保留用户真正能做出有意义判断的项。
// channels 同步自上游 docker-compose.yml 的默认 CHANNELS（111 个 TG 频道）。
var defaultConfig = map[string]string{
	"port":                               "8888",
	"proxy":                              "http://127.0.0.1:7890",
	"async_response_timeout":             "10",
	"plugin_timeout":                     "30",
	"tg_channel_timeout_seconds":         "12",
	"tg_channel_request_timeout_seconds": "12",
	"channels":                           "tgsearchers7,Aliyun_4K_Movies,yunpanx,yp123pan,yunpanxunlei,tianyifc,peccxinpd,gotopan,PanjClub,baicaoZY,MCPH02,MCPH03,bdwpzhpd,Q66Share,ucwpzy,shareAliyun,Quark_Movies,XiangxiuNBB,ucquark,xx123pan,yingshifenxiang123,zyfb123,Lsp115,taoxgzy,Channel_Shares_115,vip115hot,wp123zy,yunpan139,yunpan189,yunpanuc,yydf_hzl,leoziyuan,yoyokuakeduanju,TG654TG,QukanMovie,yeqingjie_GJG666,movielover8888_film3,Baidu_netdisk,D_wusun,FLMdongtianfudi,KaiPanshare,rjyxfx,PikPak_Share_Channel,newproductsourcing,QuarkFree,yunpanNB,kkdj001,xxzlzn,pxyunpanxunlei,jxwpzy,kuakedongman,xiangnikanj,solidsexydoll,guoman4K,zdqxm,kduanju,cilidianying,CBduanju,SharePanFilms,dzsgx,BooksRealm,douerpan,Netdisk_Movies,yunpanquark,ciliziyuanku,jzmm_123pan,wpan8,mqte5,regengguangya,regeng115,regeng123,yy80986098,pan_guangya,guangyapan_episode,guangya_hdhive,guangyapindao,quark_res,domgmingapk,dianying4k,tgbokee,ucshare,gokuapan,WFYSFX03,gimy100,gimy115iso,fcij5,xvth5,xuexiziliaobaibaoku,phzvip,jdbigdiscount,youxigs,zhoulanziyuan,seedhub_pro,jnjy_5,xxziliao,wpzyk,ruanjianfenxiang77,jpnd5,XunLeiPinDao,a123fxme,WPpindao,kuyupan,djya5,zh_vip,gdsharing,guangyaya2026,alyp_17362,baidyunpan,yunpans,rbzhwpzy,Panzi88com",
}

// config.json 的键 -> 对应的环境变量名
var cfgEnvMap = map[string]string{
	"port":                               "PORT",
	"proxy":                              "PROXY",
	"async_response_timeout":             "ASYNC_RESPONSE_TIMEOUT",
	"plugin_timeout":                     "PLUGIN_TIMEOUT",
	"tg_channel_timeout_seconds":         "TG_CHANNEL_TIMEOUT_SECONDS",
	"tg_channel_request_timeout_seconds": "TG_CHANNEL_REQUEST_TIMEOUT_SECONDS",
	"channels":                           "CHANNELS",
}

func configPath() string {
	exe, err := os.Executable()
	if err != nil {
		return "config.json"
	}
	return filepath.Join(filepath.Dir(exe), "config.json")
}

func readConfigMap() map[string]string {
	m := map[string]string{}
	data, err := os.ReadFile(configPath())
	if err != nil {
		return nil
	}
	if json.Unmarshal(data, &m) != nil {
		return nil
	}
	return m
}

// loadConfigFile 读取 config.json 并转为环境变量；文件不存在则写入默认配置
func loadConfigFile() {
	m := readConfigMap()
	if m == nil {
		m = defaultConfig
		if data, err := json.MarshalIndent(m, "", "  "); err == nil {
			_ = os.WriteFile(configPath(), data, 0644)
		}
	}
	for key, env := range cfgEnvMap {
		if v, ok := m[key]; ok {
			_ = os.Setenv(env, v)
		}
	}
	// 插件清单内化，恒定为内置全集，不受 config.json 影响、不对用户暴露
	_ = os.Setenv("ENABLED_PLUGINS", fullPluginList)
}

// runDesktop 启动内嵌服务器；能创建原生窗口则用窗口，否则回退到默认浏览器
func runDesktop() {
	setDPIAware() // 平台相关：Windows 实现声明高 DPI，其它平台为空

	pluginManager := plugin.NewPluginManager()
	if config.AppConfig.AsyncPluginEnabled {
		pluginManager.RegisterGlobalPluginsWithFilter(config.AppConfig.EnabledPlugins)
	}
	pluginCount := 0
	if config.AppConfig.AsyncPluginEnabled {
		pluginCount = len(pluginManager.GetPlugins())
	}
	config.UpdateDefaultConcurrency(pluginCount)

	searchService := service.NewSearchService(pluginManager)
	router := api.SetupRouter(searchService)
	registerDesktopRoutes(router)

	// 监听端口：优先用配置端口，被占用则自动选空闲端口
	port := config.AppConfig.Port
	ln, err := net.Listen("tcp", "127.0.0.1:"+port)
	if err != nil {
		ln, err = net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			log.Fatalf("无法监听端口: %v", err)
		}
		port = fmt.Sprintf("%d", ln.Addr().(*net.TCPAddr).Port)
	}

	srv := &http.Server{Handler: router}
	go func() {
		if err := srv.Serve(ln); err != nil && err != http.ErrServerClosed {
			log.Printf("服务器退出: %v", err)
		}
	}()

	printServiceInfo(port, pluginManager)
	pageURL := "http://127.0.0.1:" + port + "/"

	// openWindow 平台相关：Windows 原生窗口；浏览器版/其它平台直接返回 false
	if !openWindow(pageURL) {
		fmt.Println("PanSou 已启动，正在打开浏览器:", pageURL)
		fmt.Println("（关闭此窗口即可停止服务）")
		openBrowser(pageURL)
		quit := make(chan os.Signal, 1)
		signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
		<-quit
	}

	gracefulShutdown(srv)
}

// openBrowser 跨平台打开默认浏览器
func openBrowser(u string) {
	switch runtime.GOOS {
	case "windows":
		_ = exec.Command("cmd", "/c", "start", "", u).Start()
	case "darwin":
		_ = exec.Command("open", u).Start()
	default:
		_ = exec.Command("xdg-open", u).Start()
	}
}

func gracefulShutdown(srv *http.Server) {
	fmt.Println("正在关闭...")
	if globalCacheWriteManager != nil {
		_ = globalCacheWriteManager.Shutdown(10 * time.Second)
	}
	if mainCache := service.GetEnhancedTwoLevelCache(); mainCache != nil {
		_ = mainCache.FlushMemoryToDisk()
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	_ = srv.Shutdown(ctx)
}

// registerDesktopRoutes 注册界面、配置读写、体检、检测代理、重启等路由
func registerDesktopRoutes(r *gin.Engine) {
	// 内嵌界面
	r.GET("/", func(c *gin.Context) {
		data, err := webFS.ReadFile("index.html")
		if err != nil {
			c.String(http.StatusInternalServerError, "界面加载失败")
			return
		}
		c.Data(http.StatusOK, "text/html; charset=utf-8", data)
	})

	// 读取当前配置（合并默认值，避免缺字段）
	r.GET("/api/appconfig", func(c *gin.Context) {
		stored := readConfigMap()
		out := map[string]string{}
		// 只暴露 defaultConfig 中定义的受控字段，过滤掉历史遗留/未知键（如旧版本的插件配置）
		for k, v := range defaultConfig {
			if stored != nil {
				if sv, ok := stored[k]; ok {
					out[k] = sv
					continue
				}
			}
			out[k] = v
		}
		c.JSON(http.StatusOK, out)
	})

	// 保存配置（增量合并，未提交的字段保持原值）
	r.POST("/api/appconfig", func(c *gin.Context) {
		body, _ := io.ReadAll(c.Request.Body)
		incoming := map[string]string{}
		if json.Unmarshal(body, &incoming) != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "无效的配置"})
			return
		}
		cur := readConfigMap()
		if cur == nil {
			cur = map[string]string{}
		}
		for k, v := range incoming {
			cur[k] = strings.TrimSpace(v)
		}
		data, _ := json.MarshalIndent(cur, "", "  ")
		if err := os.WriteFile(configPath(), data, 0644); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, gin.H{"ok": true})
	})

	// 自动检测本机代理：依次探测常见本地代理端口
	r.POST("/api/detectproxy", func(c *gin.Context) {
		candidates := []string{
			"http://127.0.0.1:7890", "http://127.0.0.1:7897", "http://127.0.0.1:7891",
			"http://127.0.0.1:1080", "http://127.0.0.1:10809", "http://127.0.0.1:10808",
			"http://127.0.0.1:2080", "http://127.0.0.1:8889", "http://127.0.0.1:8080",
		}
		testURL := "https://www.google.com/generate_204"
		for _, p := range candidates {
			pu, err := url.Parse(p)
			if err != nil {
				continue
			}
			client := &http.Client{
				Timeout:   3 * time.Second,
				Transport: &http.Transport{Proxy: http.ProxyURL(pu)},
			}
			resp, err := client.Get(testURL)
			if err == nil {
				resp.Body.Close()
				if resp.StatusCode < 400 {
					c.JSON(http.StatusOK, gin.H{"proxy": p})
					return
				}
			}
		}
		c.JSON(http.StatusOK, gin.H{"proxy": ""})
	})

	// 重启应用（拉起新进程后退出当前进程）
	r.POST("/api/restart", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"ok": true})
		go func() {
			time.Sleep(400 * time.Millisecond)
			if exe, err := os.Executable(); err == nil {
				_ = exec.Command(exe).Start()
			}
			os.Exit(0)
		}()
	})

	// 频道体检：抓取 t.me/s/<频道> 看是否有内容
	r.POST("/api/channelcheck", func(c *gin.Context) {
		body, _ := io.ReadAll(c.Request.Body)
		var req struct {
			Channels string `json:"channels"`
		}
		_ = json.Unmarshal(body, &req)
		alive := []string{}
		dead := []string{}
		client := util.GetHTTPClient()
		re := regexp.MustCompile("tgme_widget_message_text")
		for _, ch := range strings.Split(req.Channels, ",") {
			ch = strings.TrimSpace(ch)
			if ch == "" {
				continue
			}
			ok := false
			if hreq, err := http.NewRequest("GET", "https://t.me/s/"+ch, nil); err == nil {
				hreq.Header.Set("User-Agent", "Mozilla/5.0")
				ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
				hreq = hreq.WithContext(ctx)
				if resp, err := client.Do(hreq); err == nil {
					data, _ := io.ReadAll(resp.Body)
					resp.Body.Close()
					if re.Match(data) {
						ok = true
					}
				}
				cancel()
			}
			if ok {
				alive = append(alive, ch)
			} else {
				dead = append(dead, ch)
			}
		}
		c.JSON(http.StatusOK, gin.H{"alive": alive, "dead": dead})
	})
}
