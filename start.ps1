# PanSou 启动脚本 —— 双击 start.cmd 或在本目录执行  .\start.ps1
$dir = $PSScriptRoot

$env:PORT = "8888"

# TG 频道（同步上游 docker-compose.yml 默认 111 个频道）
$env:CHANNELS = "tgsearchers7,Aliyun_4K_Movies,yunpanx,yp123pan,yunpanxunlei,tianyifc,peccxinpd,gotopan,PanjClub,baicaoZY,MCPH02,MCPH03,bdwpzhpd,Q66Share,ucwpzy,shareAliyun,Quark_Movies,XiangxiuNBB,ucquark,xx123pan,yingshifenxiang123,zyfb123,Lsp115,taoxgzy,Channel_Shares_115,vip115hot,wp123zy,yunpan139,yunpan189,yunpanuc,yydf_hzl,leoziyuan,yoyokuakeduanju,TG654TG,QukanMovie,yeqingjie_GJG666,movielover8888_film3,Baidu_netdisk,D_wusun,FLMdongtianfudi,KaiPanshare,rjyxfx,PikPak_Share_Channel,newproductsourcing,QuarkFree,yunpanNB,kkdj001,xxzlzn,pxyunpanxunlei,jxwpzy,kuakedongman,xiangnikanj,solidsexydoll,guoman4K,zdqxm,kduanju,cilidianying,CBduanju,SharePanFilms,dzsgx,BooksRealm,douerpan,Netdisk_Movies,yunpanquark,ciliziyuanku,jzmm_123pan,wpan8,mqte5,regengguangya,regeng115,regeng123,yy80986098,pan_guangya,guangyapan_episode,guangya_hdhive,guangyapindao,quark_res,domgmingapk,dianying4k,tgbokee,ucshare,gokuapan,WFYSFX03,gimy100,gimy115iso,fcij5,xvth5,xuexiziliaobaibaoku,phzvip,jdbigdiscount,youxigs,zhoulanziyuan,seedhub_pro,jnjy_5,xxziliao,wpzyk,ruanjianfenxiang77,jpnd5,XunLeiPinDao,a123fxme,WPpindao,kuyupan,djya5,zh_vip,gdsharing,guangyaya2026,alyp_17362,baidyunpan,yunpans,rbzhwpzy,Panzi88com"

# 启用的资源站插件 —— 与上游 main.go 空导入全集一致（75 个）
$env:ENABLED_PLUGINS = "488run,5266ys,aipan,btbtlb,buerchen,cldi,clmao,clxiong,cyg,diduan,djgou,duanjuw,duoduo,dy4k,dygang,dyyj,dyyjpro,erxiaopan,feikuai,gaoqing888,gying,haitunsou,hdmoli,hjzhencai,huban,hunhepan,ikantv,jsnoteclub,jutoushe,kkv,kpkuang,labi,leso,libvio,lingjisp,lou1,meitizy,melost,miosou,muou,nsgame,nyaa,ouge,pan365,panlian,pansearch,qiwei,qqpd,quark4k,quarkres,quarksoo,quarktv,rrbt,shandian,sopanya,sousou,susu,thepiratebay,ting77,u3c3,wanou,weibo,woniu,xb6v,xdpan,xiaokupan,xiaoyu,xiaozhang,yingso,yulinshufa,yunso,yunsou,zhizhen,zlxapp,zxzj"

# 关键：异步插件等待时间调大，否则首次搜索常常只返回 0 条并被缓存
# 前台等待 10 秒（重要结果前 5-8 秒就到；慢插件拖尾的边角料让后台继续补到缓存）
# 用法：先勾"强制刷新"搜一次(~10s)，想更全就去掉勾再搜一次(走缓存秒出)
$env:ASYNC_RESPONSE_TIMEOUT = "10"
$env:PLUGIN_TIMEOUT = "30"

# 关键：pansou 只认 PROXY 变量（不读系统 HTTP_PROXY）。t.me 在国内被墙，
# 不设这个则 TG 频道全部 4 秒超时返回 0。7890 是 Clash 混合端口，需保持代理软件开启。
$env:PROXY = "http://127.0.0.1:7890"

Write-Host "PanSou 启动中： http://localhost:$($env:PORT)" -ForegroundColor Green
& "$dir\PanSou.exe"
