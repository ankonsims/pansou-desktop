# PanSou 启动脚本 —— 双击 start.cmd 或在本目录执行  .\start.ps1
$dir = $PSScriptRoot

$env:PORT = "8888"

# TG 频道（已体检，只保留当前活跃且在发网盘链接的频道，2026-06 实测）
$env:CHANNELS = "tianyifc,yp123pan,xx123pan,yoyokuakeduanju,yydf_hzl,ucquark,Aliyun_4K_Movies,XiangxiuNBB,PanjClub,ucwpzy,shareAliyun,yunpanuc,yunpanxunlei,yunpanx,baicaoZY,leoziyuan,yingshifenxiang123,taoxgzy,Quark_Movies,vip115hot,gotopan,ysxb48,zyfb123,txtyzy,yunpan189,peccxinpd,bdwpzhpd,Q66Share,wp123zy,cloudtianyi,yunpan139"

# 启用的资源站插件 —— 全部 90 个（不设此变量则一个都不启用）
# 已剔除纯磁力/BT 插件(nyaa,thepiratebay,u3c3,yuhuage)——噪音大且拖慢搜索
$env:ENABLED_PLUGINS = "ahhhhfs,aikanzy,alupan,ash,bixin,cldi,clmao,clxiong,cyg,daishudj,ddys,discourse,djgou,duanjuw,duoduo,dyyj,dyyjpro,erxiao,feikuai,fox4k,gaoqing888,gying,haisou,hdmoli,hdr4k,huban,hunhepan,javdb,jikepan,jsnoteclub,jupansou,jutoushe,kkmao,kkv,labi,leijing,libvio,lingjisp,lou1,meitizy,melost,miaoso,mikuclub,mizixing,muou,nsgame,ouge,pan666,panlian,pansearch,panta,panwiki,panyq,panzun,pianku,pioz,qingying,qiwei,qqpd,quark4k,quarksoo,quarktv,qupanshe,qupansou,sdso,shandian,sousou,susu,wanou,weibo,wuji,xb6v,xdpan,xdyh,xiaoji,xiaozhang,xinjuc,xuexizhinan,xys,yiove,ypfxw,yulinshufa,yunso,yunsou,zhizhen,zxzj"

# 关键：异步插件等待时间调大，否则首次搜索常常只返回 0 条并被缓存
# 前台等待 10 秒（重要结果前 5-8 秒就到；慢插件拖尾的边角料让后台继续补到缓存）
# 用法：先勾"强制刷新"搜一次(~10s)，想更全就去掉勾再搜一次(走缓存秒出)
$env:ASYNC_RESPONSE_TIMEOUT = "10"
$env:PLUGIN_TIMEOUT = "30"

# 关键：pansou 只认 PROXY 变量（不读系统 HTTP_PROXY）。t.me 在国内被墙，
# 不设这个则 TG 频道全部 4 秒超时返回 0。7890 是 Clash 混合端口，需保持代理软件开启。
$env:PROXY = "http://127.0.0.1:7890"

Write-Host "PanSou 启动中： http://localhost:$($env:PORT)" -ForegroundColor Green
Write-Host "搜索页面：用浏览器打开 $dir\index.html" -ForegroundColor Green
Start-Process "$dir\index.html"
& "$dir\pansou.exe"
