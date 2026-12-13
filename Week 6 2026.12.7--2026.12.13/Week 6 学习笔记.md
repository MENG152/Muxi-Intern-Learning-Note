# Linux 内核和操作系统的关系
一个完整的操作系统 = 内核 + 系统软件（Shell、C库、文件管理工具）+ 用户界面（图形界面或命令行）

# Linux 的基本目录结构（需要背）
· bin = Binaries（二进制文件）👉 存放普通用户能敲的命令（比如 ls、cp）。
· sbin = Superuser Binaries 👉 存放超级管理员（root）才能用的命令（比如 reboot、fdisk）。注意多了一个 s，代表 super。
· boot = Boot 👉 启动。存放系统启动所需的核心文件（千万别乱删，删了系统就起不来）。
· dev = Devices 👉 设备。这里存放硬件设备文件，在 Linux 里“一切皆文件”，硬盘、鼠标都在这里。
· etc = Etcetera（等等/杂项）👉 历史上它是放杂项的地方，现在专门用来存配置文件。比如网络配置、密码文件（/etc/passwd）都在这。
· home = Home 👉 普通用户的家。你的个人文件、桌面、下载都在这里。
· root = Root 👉 超级管理员（最高权限用户）的家。普通用户不能进。
· lib = Libraries 👉 库文件。相当于 Windows 里的 .dll 文件，提供给程序调用的公共代码。
· usr = Unix System Resources 👉 这是一个历史遗留名字，可以理解为“用户软件安装区”。
· var = Variable 👉 变化的。这里存放经常改变的数据，比如日志（logs）、邮箱、网站数据库等。

# Linux 常用命令
|分类|命令|英文全称|作用说明|常用示例||
|---|---|---|---|---|---|
|**目录操作**|pwd|Print Working Directory|打印当前工作目录|`pwd`||
||ls|List|列出目录内容；`-l`详细信息，`-a`显示隐藏文件|`ls -la`||
||cd|Change Directory|切换目录|`cd /home`、`cd ..`||
||mkdir|Make Directory|创建目录；`-p`递归创建多层目录|`mkdir -p test/abc`||
||rmdir|Remove Directory|删除空目录|`rmdir testdir`||
|**文件操作**|touch|touch（本意触碰，更新时间戳，常用来新建空文件）|创建空文件 / 更新文件时间戳|`touch demo.txt`||
||cp|Copy|复制文件 / 目录；`-r`复制文件夹|`cp file.txt /tmp`、`cp -r dir1 dir2`||
||mv|Move|移动文件 / 重命名|`mv old.txt new.txt`||
||rm|Remove|删除文件；`-r`递归删目录，`-f`强制删除|`rm -rf testdir` ⚠慎用||
||cat|concatenate（连接，把文件内容连接输出）|一次性查看文件全部内容|`cat readme.md`||
||less|less（分页阅读器）|分页查看文件，支持上下翻页|`less log.txt`||
||head|head（头部）|查看文件前 N 行，默认 10 行|`head -n 20 log.txt`||
||tail|tail（尾部）|查看末尾 N 行；`-f`实时跟踪日志|`tail -f app.log`||
|**文本处理**|grep|Global Regular Expression Print|全局正则表达式打印，文本搜索匹配字符串；`-i`忽略大小写|`grep "error" log.txt`||
||echo|echo（回声）|输出文本，可写入文件|`echo "hello" > a.txt`||
||vim|Vi IMproved|vi 增强版，文本编辑器|`vim test.txt`||
||wc|Word Count|统计行数、单词数、字符数|`wc -l file.txt`（统计行数）||
||sed|Stream Editor|流式文本编辑器（替换、删除）|`sed 's/old/new/g' file.txt`||
||awk|Aho, Weinberger, Kernighan（三位作者名字缩写）|文本分析、格式化输出|`awk '{print $1}' data.txt`||
|**权限用户**|chmod|Change Mode|修改文件 / 目录权限|`chmod 755 run.sh`||
||chown|Change Owner|修改文件所有者|`chown user:group file.txt`||
||useradd|User Add|添加用户|`useradd testuser`||
||passwd|Password|修改用户密码|`passwd testuser`||
||su|Substitute User|替换用户，切换用户|`su root`||
|**进程 & 系统**|ps|Process Status|进程状态，查看进程；`ps aux`查看全部进程|`ps aux|grep java`|
||top|top（顶部，实时资源排行）|实时查看系统资源与进程|`top`||
||kill|kill（终止）|终止进程|`kill -9 进程号`||
||df|Disk Free|磁盘剩余空间；`-h`人性化单位|`df -h`||
||du|Disk Usage|磁盘占用，查看目录大小；`-sh`汇总大小|`du -sh /var`||
||free|free（空闲）|查看内存使用|`free -h`||
||uname|Unix Name|查看系统信息；`-a`完整信息|`uname -a`||
|**网络**|ping|Packet Internet Groper|测试网络连通|`ping baidu.com`||
||ip|Internet Protocol|网络 IP 工具（替代 ifconfig）|`ip addr`||
||curl|Client URL|客户端 URL 工具，网络请求，访问网页接口|`curl https://www.baidu.com`||
||wget|World Wide Web get|网页下载工具|`wget https://xxx/file.zip`||
|**压缩解压**|tar|Tape Archive|磁带归档，打包 / 解压 tar 包|`tar -zcvf out.tar.gz dir/` 压缩`tar -zxvf out.tar.gz` 解压||
||zip|zip（压缩格式名）|zip 压缩|`zip -r pack.zip dir/`||
||unzip|unzip|解压 zip 包|`unzip pack.zip`||
|**其他**|man|manual|查看命令帮助手册|`man ls`||
||history|history（历史）|查看历史执行命令|`history`||
||sudo|Super User Do|超级用户执行，管理员权限|`sudo apt update`||
||> / >>|重定向符号，无全称|输出重定向；> 覆盖，>> 追加|`echo 123 > a.txt`||

# Docker 是什么

**Docker 是一个容器化平台**，简单一句话：**把应用程序 + 它依赖的所有东西打包成一个独立的“容器”，保证在任何机器上都能一模一样运行**。

> 经典一句话：**一次打包，到处运行**。

## 先理解核心概念

### 1. 镜像（Image）

镜像就是**打包好的模板**（只读）。 里面包含：程序代码、运行环境、库文件、配置。 类比：**安装包 / 蛋糕配方**

- 例如：`mysql:8.0` 镜像，就是预装好了 MySQL8.0 的完整环境。

### 2. 容器（Container）

**镜像运行起来的实例**，是独立运行的进程。 类比：**按照配方烤出来的蛋糕**

- 一个镜像可以启动很多个独立容器，容器之间互相隔离。
    
    > 容器不是虚拟机！
    

### 3. Docker引擎(Docker Engine)

后台服务，负责管理镜像、容器、网络、存储。

### 4. Dockerfile

文本文件，写好构建镜像的步骤，用来**自定义构建镜像**。

### 5. 仓库（Docker Hub）

公共镜像仓库，类似应用商店，可以直接拉取别人做好的镜像（mysql、redis、mongodb等）。

## 🆚 容器 vs 虚拟机（重点考点）

- **虚拟机**：完整模拟一整套操作系统（内核+硬件），体积大、启动慢，资源占用高。
- **Docker容器**：**共享宿主机的操作系统内核**，只打包应用和依赖。体积小，秒级启动，占用资源少。

> 隔离程度：虚拟机 > Docker容器 性能、启动速度：Docker > 虚拟机

## 举个直观例子

你开发了一个网站，需要：Python + MongoDB + 各种依赖库。

- 传统方式：换一台电脑，要手动装Python、装MongoDB，版本不对就会报错（“在我电脑上能跑，你电脑不行”）
- Docker方式：写好Dockerfile打包成镜像。其他人只需要拉取镜像，一条命令启动容器，环境完全一致，不会出现环境问题。

## 常用基础命令（入门必记）

```
# 拉取镜像（从Docker Hub下载）
docker pull mongo

# 查看本地镜像
docker images

# 基于镜像启动容器
docker run --name mymongo -d mongo

# 查看正在运行的容器
docker ps

# 停止容器
docker stop mymongo

# 删除容器
docker rm mymongo

# 删除镜像
docker rmi mongo
```

## Docker 的优缺点

✅ 优点

1. 环境一致性：开发、测试、生产环境统一，解决环境冲突
2. 轻量：秒级启动，资源占用低
3. 可移植：打包好的镜像，任何装有Docker的机器都能跑
4. 隔离：容器之间互不干扰

❌ 缺点

1. 共享宿主机内核，隔离性弱于虚拟机
2. 不适合图形界面程序
3. Windows/Mac上底层还是跑了轻量虚拟机

## 典型使用场景

- 快速部署数据库（MySQL、MongoDB、Redis），不用本地安装
- 项目开发，统一团队开发环境
- 微服务部署，每个微服务单独放在容器

要不要我给你演示一条完整命令，**直接启动一个MongoDB容器**，刚好衔接前面数据库的例子？

# 物理机、虚拟机和Docker的区别
- 物理机：真实的硬件设备
- 虚拟机：虚拟出一台完整的电脑
- Docker：一个容器化平台

# 镜像源
## 什么是镜像源
- 某个软件仓库或镜像仓库的“镜像站点”（“镜像”是内容副本的意思）。它保存着和原始仓库相同或近似的内容，但通常部署在更近、访问更快的服务器上，用来加速下载、提高可用性。
## 为什么需要镜像源
- 原始仓库往往在国外，直接下载可能慢、不稳定甚至连不上。镜像源相当于把原始仓库的内容同步一份到本地/区域服务器。


# Docker Desktop 是什么
你下载的 Docker Desktop 是一个“全家桶”式的管理软件，相当于你在 Windows 上的** Docker 总控制台**。

如果把刚才的 WSL 比作我们建的“Linux 小房间”，那么 Docker Desktop 就是住在里面的“大管家”+“遥控器”。

具体来说，这个安装包给你带来了四样东西：

1. 看得见的“遥控器”（图形界面 GUI）

你以后可以在电脑右下角或桌面看到一个小鲸鱼图标。点开它，你可以直观地看到你下载了哪些“镜像”（比如 MySQL），运行了哪些“容器”，占用了多少 CPU 和内存。不用敲代码也能用鼠标点击来启动和停止服务。

2. 敲代码的“对讲机”（命令行 CLI）

就是你之后要用的 docker run... 这些命令。虽然你在 Windows 的 cmd 或 PowerShell 里敲命令，但其实是 Docker Desktop 在后台接收指令，并转达给 Linux 小房间里的引擎。

3. 真正的“发动机”（Docker Engine）

真正干活的程序。因为 Windows 本身跑不了 Docker，Docker Desktop 在安装时，会自动把“发动机”塞进刚才那个 WSL 的 Linux 环境里，让它默默在后台运转。

4. 配套的“工具箱”

它里面还附带了 Docker Compose（用来一键启动多个容器，比如同时启动 MySQL 和 Redis）以及 Kubernetes（高级容器编排工具），虽然你现在用不到，但以后做开发迟早会碰到。

---

💡 为什么 Windows 用户要用 Docker Desktop？

在纯 Linux 系统里，装 Docker 只需要敲几行命令，根本没有“Desktop”这个东西。但 Windows 和 Mac 没有原生的 Linux 内核，所以官方专门开发了 Docker Desktop 这个“全家桶”，帮你把底层配置（比如刚才折腾的 WSL）、网络、文件共享全部打包搞定。

总结一下：
你下载的 Docker Desktop 就是一个让你能在 Windows 上舒舒服服使用 Docker 的桥梁和操作台。它已经成功包裹了底层的一切复杂性。

现在它已经安顿好了，你要不要打开它，准备用它在那个 Linux 小房间里拉取你的第一个 MySQL 镜像了？

# 后台处理WSL组件遇到阻碍
安装进度条卡在“Gathering required information”这里，通常意味着系统在后台处理 WSL 组件时遇到了阻碍。这多半是旧版本的残留冲突或系统服务未正常响应，并非死机，可以按照下面的步骤来解决。

🛠️ 分步解决方案

1. 强制关闭卡住的安装程序
按 Ctrl + Shift + Esc 打开任务管理器，在“详细信息”或“进程”列表中找到 msiexec.exe 或 Windows Subsystem for Linux，右键点击“结束任务”。

2. 清理可能残留的旧版本
以管理员身份打开 PowerShell（在开始菜单搜索 PowerShell，右键选择“以管理员身份运行”），然后执行以下命令：

```powershell
Get-AppxPackage -AllUsers -Name "*WindowsSubsystemforLinux*" | Remove-AppxPackage -AllUsers
```

执行后如果没有任何报错，就说明没有冲突的残留包。

3. 检查并启动 Windows Installer 服务
按 Win + R 键，输入 services.msc 并回车。在服务列表中找到 Windows Installer，右键点击它并选择“启动”或“重新启动”。

4. 修复 Windows 组件存储
以管理员身份打开 PowerShell，依次运行以下两条命令（每输完一条按一次回车）：

```powershell
DISM /Online /Cleanup-Image /RestoreHealth
sfc /scannow
```

等待两条命令均执行完毕后，重启电脑。

5. 使用 .msixbundle 格式重新安装
微软官方推荐通过 Add-AppxPackage 命令来安装 .msixbundle 格式的包。请前往 WSL Releases 页面，下载最新版的 .msixbundle 文件（通常约 400-500MB，文件名类似 Microsoft.WSL_x.x.x.x_x64_ARM64.msixbundle）。
下载完成后，在管理员 PowerShell 中执行以下命令（请将路径替换为你实际的文件路径）：

```powershell
Add-AppxPackage -Path "C:\Users\你的用户名\Downloads\Microsoft.WSL_2.9.10.0_x64_ARM64.msixbundle"
```

安装完成后，可以运行 wsl --status 来检查版本号，确认是否安装成功。

💡 其他排查方向

如果上述步骤仍未解决，可以检查网络连接或临时关闭安全软件，排除网络或拦截问题。

如果所有方法都无效，最后的手段是考虑系统还原或重装，但这通常不作为首选方案。

---

安装完成后，就可以继续启动 Docker Desktop 了。如果在后续步骤中遇到新问题，随时可以再问我～

# Windows Install
你刚才问的 Windows Installer（也就是你在任务管理器里看到的那个东西），简单来说，它是 Windows 系统自带的“软件安装大管家”。

它的主要工作就是：专门负责安装、修改和卸载 .msi 格式的软件。

📦 它具体在干嘛？

在 Windows 里，软件安装包主要有两种：

1. .exe 格式：这是最常见的程序，双击就能运行，软件开发者自己写好了安装逻辑。
2. .msi 格式（Microsoft Installer）：这是微软官方推荐的标准化安装包。这种包自己不能直接运行，必须由“Windows Installer”这个管家来接管。

当你双击一个 .msi 文件（比如你刚才下载的 wsl.2.9.10.0.x64.msi）时，这个管家就会跳出来做以下几件事：

· 解压文件：把软件里的文件准确放到 C 盘的各个文件夹里。
· 写注册表：告诉系统“我装了这个软件，它能干嘛”。
· 建快捷方式：在桌面或开始菜单建图标。
· 记录日志：它会记下自己干了什么，这样以后你要卸载或者软件坏了要“修复”时，它就能按记录反向操作。

🔍 为什么你之前会卡住？

你刚才安装 WSL 的 .msi 包时，卡在“Gathering required information（收集所需信息）”，其实就是这个管家在干活，但它“卡壳”了。
可能是它在检查系统环境时连不上微软的服务器，或者是后台有别的安装进程跟它冲突了，导致它一直在原地转圈。

💡 和 .exe 的区别

你可以把 .exe 想象成外卖员直接送到你家门口；而 .msi 是快递放进了小区驿站，必须由“Windows Installer”这个驿站管理员来入库、通知你、再交给你。

总结：
它就是一个系统底层的基础服务，平时不占用资源，只有在你安装或卸载软件的时候才会被唤醒。我让你重新启动它，就是为了让它恢复正常工作，好顺利把你下载的 WSL 装进电脑里。

# 在Docker中下载mySQL
```bash
docker run -d --name mysql -e MYSQL_ROOT_PASSWORD=123456 -p 3306:3306 -v mysql_data:/var/lib/mysql mysql:8
```

等待下载和启动

按下回车后，你会看到它开始显示 Pulling（拉取）或者跑进度条。因为刚才配置了国内加速器，速度应该会比较快。

（这行命令的意思我给你翻译一下：）

· mysql:8：告诉 Docker 去下载 MySQL 8 版本的镜像。
· MYSQL_ROOT_PASSWORD=123456：把 MySQL 的 root 密码设为 123456。
· -p 3306:3306：把你电脑的 3306 端口让出来，连到容器的 3306 端口。
· -v mysql_data...：给你的数据建个保险箱，以后就算把容器删了，数据也不会丢。

# Docker 基本命令详解（含英文原义，便于记忆）

先记住一条**命名规律**，比死记命令有效得多：

Docker 的命令几乎是统一句式 —— `docker <对象 OBJECT> <动作 COMMAND>`，例如 `docker image pull`、`docker container ls`。而 `docker ps`、`docker images`、`docker rmi` 这些是早期留下的**简写别名**。理解了对象，就能推理出大部分命令。

（Docker 这个名字本身就是“码头工人 dock worker”，镜像 image 是“集装箱”，容器 container 就是“货柜”，这套隐喻贯穿了整个工具的命名。）

---

## 一、镜像 Image

**`docker pull nginx:latest`** — _pull = 拉取_ Download an image from a registry. 从远程仓库把镜像下载到本地。

```
docker pull nginx          # 不写 tag 默认 latest
docker pull nginx:1.25     # tag = 标签/版本
```

**`docker images`** — _images = 镜像的复数_ List local images. 列出本地所有镜像。等同于完整写法 `docker image ls`（ls = list）。

|列|全称|含义|
|---|---|---|
|REPOSITORY|repository|仓库名，即镜像属于哪个项目|
|TAG|tag|标签，通常是版本号|
|IMAGE ID|image identifier|镜像唯一 ID（前12位即可用）|
|SIZE|size|体积，注意是**压缩后**的共享层总和|

**`docker rmi <镜像>`** — _rmi = remove image_ Remove a local image. 删除本地镜像。若该镜像正被容器使用，需先 `docker rm` 容器或加 `-f`（force，强制）。

**`docker build -t myapp:v1 .`** — _build = 构建_ Build an image from a Dockerfile. 依据当前目录的 `Dockerfile` 构建镜像。`-t` = **tag**，给镜像打名字和版本；末尾的 `.` 是**构建上下文 context**，表示把当前目录发给 Docker 引擎。

**`docker tag myapp:v1 user/myapp:v1`** — _tag = 打标签_ Create an alias for an image. 为镜像额外起一个名字，推送仓库前必须有 `仓库用户名/镜像名:版本` 这样带命名空间的名称。

**`docker push user/myapp:v1`** — _push = 推送_ Upload an image to a registry. 推送到 Docker Hub 或私有仓库。**注意：push 前必须已经登录**（`docker login`）。

**`docker history <镜像>`** — _history = 历史_ Show the layer-by-layer build history. 查看镜像的每一层是怎么来的，排查“镜像为什么这么大”时很有用。

**`docker save / docker load`** — _save/load = 保存/加载_

```
docker save -o myapp.tar myapp:v1    # -o = output，导出成 tar 文件
docker load -i myapp.tar             # -i = input，从 tar 恢复镜像
```

把镜像导出成一个文件，可以拷到没有网络的机器上。**这是镜像级别的搬运**，保留全部层信息。

---

## 二、运行容器：`docker run` 及其参数

**`docker run`** — _run = 运行（用镜像新建并启动一个容器）_

```
docker run -d --name web -p 8080:80 -v ./html:/usr/share/nginx/html nginx
```

这句话的含义：**detached（后台）**启动一个名为 web 的容器，把宿主机 8080 **publish（发布/映射）**到容器 80 端口，并把当前目录的 html 文件夹作为 **volume** 挂到容器的网站目录。

参数逐个拆开，记住英文原词就不会忘：

|参数|英文全称|含义|
|---|---|---|
|`-d`|**d**etached|脱离终端、后台运行，返回容器 ID|
|`-i`|**i**nteractive|保持标准输入打开，能与容器交互|
|`-t`|**t**ty（teletypewriter，电传打字机）|分配一个伪终端，让你看到命令行提示符|
|`-it`|interactive + tty|两者合用的固定搭配，进容器必须的|
|`--name`|name|给容器起名字，不起就随机生成如 `clever_einstein`|
|`-p`|**p**ublish|发布端口，格式 `宿主机端口:容器端口`|
|`-P`|publish **a**ll|大写 P 是随机映射所有 `EXPOSE` 的端口|
|`-v`|**v**olume|挂载卷/目录，格式 `宿主机:容器`|
|`--mount`|mount|更明确的挂载写法，推荐生产环境用|
|`-e`|**e**nvironment|传环境变量，如 `-e MYSQL_ROOT_PASSWORD=123`|
|`--rm`|**r**e**m**ove|容器退出后自动删除，适合一次性任务|
|`--restart`|restart policy|重启策略：`no` / `on-failure` / `always` / `unless-stopped`|
|`--network`|network|指定加入哪个网络|
|`-w`|**w**orkdir|指定容器内的工作目录|
|`--entrypoint`|entry point|覆盖镜像的入口命令|

**小提醒：`-p 8080:80` 的方向永远是“宿主机 : 容器”**，写反了是新手第一大错。记法：左边是你要在浏览器敲的端口，浏览器在宿主机上。

另外，`-f` 这个短参数在不同命令里含义不同，容易混：

- `docker logs -f` → **f**ollow，持续跟踪输出
- `docker rm -f` → **f**orce，强制删除
- `docker ps -f` → **f**ilter，按条件过滤

**`docker run` 背后其实做了 5 件事**，理解这个流程能解释很多现象：

1. 检查本地有没有该镜像，没有就自动 `pull`
2. 用镜像的只读层创建一个可写层（container layer）
3. 创建虚拟网络接口，分配 IP
4. 启动镜像中 `ENTRYPOINT` / `CMD` 指定的进程
5. 该进程是容器的 **1 号进程**，它退出容器就结束 —— 这就是为什么“容器里跑的服务一停，容器就停了”

---

## 三、容器的日常操作

**`docker ps`** — _ps = **p**rocess **s**tatus，进程状态_ List running containers. 列出正在运行的容器。完整写法 `docker container ls`。

|参数|英文|作用|
|---|---|---|
|`-a`|**a**ll|显示所有容器，含已退出的|
|`-q`|**q**uiet|只输出容器 ID，常配合其他命令批量操作|
|`-l`|**l**atest|只显示最近创建的那个|
|`-s`|**s**ize|额外显示容器占用的磁盘大小|
|`-f`|**f**ilter|过滤，如 `-f status=exited`|

**重要概念：容器执行完命令变成 `Exited` 状态，并不会消失。** `docker ps` 看不到它，必须 `docker ps -a`。很多人误以为“容器没了”，其实是躺在那里占磁盘。

**`docker start / stop / restart / kill <容器>`** — 分别是启动 / 停止 / 重启 / 强制杀死容器。 `stop` 是发 SIGTERM 信号让进程体面退出（默认等 10 秒），`kill` 是直接 SIGKILL 一击毙命。要调等待时间用 `docker stop -t 30 web`（t = **t**imeout）。

**`docker rm <容器>`** — _rm = remove_ Delete a container. 删除容器。加 `-f` 可强制删除运行中的容器（等于先 kill 再 rm）。**容器删除后，写在容器内部的文件就永久丢失了。**

**`docker exec -it web bash`** — _exec = execute，执行_ Run a command inside a running container. 在运行中的容器里执行命令，最常用的就是开个 shell 进去看。`/bin/bash` 不存在时（如 alpine 镜像）改用 `sh`。

**`docker logs -f --tail 100 web`** Fetch container logs. 取容器主进程的标准输出。

- `-f` = **f**ollow，像 `tail -f` 一样持续滚动
- `--tail 100` = 只看最后 100 行
- `--since 10m` = 只看最近 10 分钟（since = 自…以来）

**为什么容器日志用 `docker logs` 而不是去容器里找文件？** 因为 Docker 把容器主进程的 stdout/stderr 统一收集到了宿主机的 json 文件里，这是“日志应输出到标准输出”这一容器规范的由来。

**`docker inspect web`** — _inspect = 检查、查验_ Return detailed JSON metadata. 返回容器的完整配置详情，包括 IP、挂载、环境变量、启动命令等。看某一项可以配合 `--format`：

```
docker inspect -f '{{.NetworkSettings.IPAddress}}' web   # -f = format
```

**`docker stats`** — _stats = statistics，统计_ Live resource usage. 实时显示 CPU、内存、网络、磁盘 IO 占用，类似 `top`。

**`docker cp`** — _cp = copy_ Copy files between container and host. 容器与宿主机之间拷文件。

```
docker cp web:/etc/nginx/nginx.conf ./     # 从容器拷出来（冒号前是容器）
docker cp ./index.html web:/usr/share/nginx/html/   # 拷进容器
```

**`docker attach web`** — _attach = 附着_ Attach to the container's main process. 接到容器 1 号进程的终端上。**危险点：按 Ctrl+C 会把容器一起停掉。** 所以日常调试一律用 `exec`，两者的区别是：`exec` 是**新开一个进程**，`attach` 是**接管已有进程**。

---

## 四、网络 Network

**`docker network ls` / `create` / `inspect` / `rm`**

```
docker network create mynet
docker run -d --network mynet --name db mysql
docker run -d --network mynet --name app myapp
```

同一网络内的容器可以**用容器名当主机名互相访问**（Docker 内置了 DNS 解析，这是 user-defined bridge 网络相对默认 bridge 网络的核心优势）。

一个必踩的坑：**容器里的 `localhost` 指的是容器自己，不是宿主机。** 要连宿主机的服务，Mac/Windows 用 `host.docker.internal`，Linux 用宿主机实际 IP 或 `--network host`。

---

## 五、数据卷 Volume

**`docker volume ls` / `create` / `inspect` / `rm` / `prune`**

```
docker volume create myvol
docker run -d -v myvol:/var/lib/mysql mysql
```

两种挂载方式的区别，英文名就说明了性质：

- **named volume（命名卷）**：`-v myvol:/data`，由 Docker 管理，存放在 `/var/lib/docker/volumes/`，**推荐用于数据库等需要持久化的数据**
- **bind mount（绑定挂载）**：`-v ./src:/app`，直接映射宿主机的一个目录，**适合开发时改代码即时生效**

---

## 六、系统与清理

**`docker version`** — 分别显示 Client（客户端）和 Server/Engine（服务端）版本，两者版本不一致是排查问题的第一步。

**`docker info`** — 引擎的完整运行信息：容器数、镜像数、存储驱动、内核版本等。

**`docker system df`** — _df = **d**isk **f**ree，磁盘剩余_ Show disk usage. 查看镜像、容器、卷、构建缓存各占多少空间。**磁盘莫名少了几十 G 时先跑这个。**

**`docker system prune`** — _prune = 修剪、剪除（园艺用语，剪掉枯枝）_ Clean up unused data. 清理无用数据。

|命令|清理范围|
|---|---|
|`docker system prune`|停止的容器 + 悬空镜像（dangling，无标签的）+ 未使用的网络|
|`docker system prune -a`|再加上所有没被容器引用的镜像|
|`docker system prune -a --volumes`|再加上未使用的卷|

**第二条命令会导致数据丢失，因为卷被删除了，数据库数据也就没了。** 生产机器上执行前务必确认。

---

## 七、Docker Compose（多容器编排）

Compose 用一个 YAML 文件描述整套服务，命令更少更整齐：

```
docker compose up -d        # up = 拉起全部服务；-d 后台
docker compose down         # down = 拆掉容器和网络（-v 连卷一起删）
docker compose ps           # 看服务状态
docker compose logs -f app  # 看某个服务的日志
docker compose exec app sh  # 进某个服务的容器
docker compose build        # 重新构建
docker compose restart app  # 只重启某个服务
```

**`up` 和 `down` 是天生一对的英文对仗**：up = bring up（把服务立起来），down = tear down（拆掉）。要改配置后重建，用 `docker compose up -d --build`。

---

## 八、一页纸缩写总表（背这个就够）

| 缩写          | 英文全称                             | 中文                 |
| ----------- | -------------------------------- | ------------------ |
| `ps`        | process status                   | 进程状态               |
| `ls`        | list                             | 列出                 |
| `rm`        | remove                           | 删除                 |
| `rmi`       | remove image                     | 删除镜像               |
| `cp`        | copy                             | 复制                 |
| `-d`        | detached                         | 后台脱离               |
| `-i`        | interactive                      | 交互                 |
| `-t`        | tty                              | 伪终端                |
| `-p`        | publish                          | 发布端口               |
| `-P`        | publish all                      | 随机映射全部端口           |
| `-v`        | volume                           | 卷                  |
| `-e`        | environment                      | 环境变量               |
| `-a`        | all                              | 全部                 |
| `-q`        | quiet                            | 只输出 ID             |
| `-f`        | follow / force / filter / format | 跟踪 / 强制 / 过滤 / 格式化 |
| `-t`（build） | tag                              | 标签                 |
| `-o`        | output                           | 输出                 |
| `-i`（load）  | input                            | 输入                 |
| `-w`        | workdir                          | 工作目录               |
| `--rm`      | remove                           | 退出即删               |
| `exec`      | execute                          | 执行                 |
| `attach`    | attach                           | 附着                 |
| `inspect`   | inspect                          | 查验                 |
| `stats`     | statistics                       | 统计                 |
| `prune`     | prune                            | 修剪清理               |

---

## 九、最容易搞混的四组命令

1. **`run` vs `start`**：`run` 是**用镜像新建**一个容器并启动；`start` 是启动一个**已经存在**的容器。所以 `run` 执行多次会得到多个容器，`start` 多次只会启停同一个。
2. **`exec` vs `attach`**：`exec` 新开进程，退出不影响容器；`attach` 接管主进程，Ctrl+C 可能停掉容器。
3. **`ps` vs `ps -a`**：不加 `-a` 看不见已退出的容器，这是“容器去哪了”的九成答案。
4. **`save/load` vs `export/import`**：`save/load` 针对**镜像**，保留分层和元数据；`export/import` 针对**容器**，导出的是一份扁平的文件系统快照，会丢历史层。日常搬镜像用前者。

---

如果你想真正记牢，建议按这个顺序动手一遍：`pull` 一个 nginx → `run -d -p` 起起来 → 浏览器访问 → `logs` 看日志 → `exec` 进去翻文件 → `stop` 再 `start` → `rm` 删掉。跑通这一圈，上面九成命令就成肌肉记忆了。需要我帮你写一套“Nginx + MySQL + 前端”的实操练习步骤吗？

# Docker Compose 简单使用

一句话理解：**Compose 让你用一个 YAML 文件描述“整套系统由哪些容器组成、各自怎么配置”，然后用一两条命令一次性拉起或拆掉。** 不用再手写一长串 `docker run`。

它解决的核心痛点是：上一条消息里那个 `docker run -d -p ... -v ... -e ...` 一旦变成三个容器互相依赖，命令就长得没法维护了 —— Compose 把这些**声明式地写进文件**（declarative，声明式：只描述“要什么状态”，不描述“怎么一步步做”）。

---

## 一、先看清安装的版本

历史上是两套东西，命令差一个横杠，很多教程混着写会让人踩坑：

|命令|版本|语言实现|建议|
|---|---|---|---|
|`docker-compose`|Compose **V1**|Python|**已停止维护**，别用了|
|`docker compose`|Compose **V2**|Go，作为 docker 插件|现在都用这个|

验证一下：

```
docker compose version     # 注意是空格，不是横杠
```

另外：**新版 Compose 文件开头的 `version: "3.8"` 这一行已经作废**（obsolete），写了会被忽略甚至警告。网上大量老教程还带着它，照着抄会困惑 —— 直接不写就行。

---

## 二、30 秒最小例子

在你项目目录下新建 `compose.yaml`：

```
services:
  web:
    image: nginx
    ports:
      - "8080:80"
```

然后：

```
docker compose up -d      # 拉起
# 浏览器访问 http://localhost:8080
docker compose down       # 拆掉
```

就这两步。`up` 会自动 pull 镜像、创建网络、启动容器。

**文件名**：Compose 会自动按顺序找 `compose.yaml` → `compose.yml` → `docker-compose.yaml` → `docker-compose.yml`。官方现在推荐 `compose.yaml`（最简）。想指定别的文件用 `-f`（file）：`docker compose -f prod.yaml up -d`。

---

## 三、YAML 结构：只有三层

```
services:       # 服务：每个服务 ≈ 一个容器
  <服务名>:
    ...

volumes:        # 顶层声明命名卷（可选）
  <卷名>:

networks:       # 顶层声明网络（可选）
  <网络名>:
```

**`services` 下面的每个键名就是“服务名”**，它会变成容器名的一部分，**同时也是一个可用的主机名** —— 服务之间可以直接用服务名互相访问，这是 Compose 最方便的地方（`db:3306`、`api:3000` 这样写就行，不用管 IP）。

---

## 四、服务里最常用的字段

```
services:
  web:
    image: nginx:1.25              # 用现成镜像
    # build: ./web                 # 或者从 Dockerfile 构建（二选一）
    container_name: my-web         # 自定义容器名（一般不写，见下方坑）
    ports:
      - "8080:80"                  # 宿主机:容器
    volumes:
      - ./html:/usr/share/nginx/html      # bind mount，开发用
      - nginx_logs:/var/log/nginx         # named volume，持久化用
    environment:
      TZ: Asia/Shanghai
      DEBUG: "true"                # 布尔和数字建议加引号
    env_file:
      - .env                       # 从文件批量导入环境变量
    command: ["nginx", "-g", "daemon off;"]   # 覆盖镜像默认命令
    restart: unless-stopped        # no / always / on-failure / unless-stopped
    depends_on:
      - api                        # 简单版：只保证启动顺序
    networks:
      - backend
```

字段的英文原义，记住这些就不会用错：

|字段|英文含义|作用|
|---|---|---|
|`image`|镜像|直接使用现成镜像|
|`build`|构建|指定 Dockerfile 所在目录，与 `image` 互斥|
|`ports`|端口发布|对外暴露到宿主机|
|`expose`|暴露（仅内部）|只在容器网络内可见，不映射到宿主机|
|`volumes`|卷|数据挂载与持久化|
|`environment`|环境|环境变量，写成键值对|
|`env_file`|环境文件|从 `.env` 类文件读取变量|
|`command`|命令|覆盖镜像的 CMD|
|`entrypoint`|入口点|覆盖镜像的 ENTRYPOINT|
|`restart`|重启策略|容器崩溃/重启后是否自动拉起|
|`depends_on`|依赖|启动顺序依赖|
|`healthcheck`|健康检查|判断容器是否“真的可用”|
|`working_dir`|工作目录|容器内的当前目录|

---

## 五、一个真正能用的例子：前端 + 后端 + 数据库

```
services:
  web:
    image: nginx:1.25
    ports:
      - "8080:80"
    volumes:
      - ./dist:/usr/share/nginx/html:ro     # :ro = read-only，只读更安全
    depends_on:
      - api

  api:
    image: node:20-alpine
    working_dir: /app
    volumes:
      - ./api:/app
    command: sh -c "npm install && npm start"
    environment:
      DB_HOST: db
      DB_USER: appuser
      DB_PASS: apppass
    depends_on:
      db:
        condition: service_healthy         # 长写法：等数据库“真的就绪”

  db:
    image: mysql:8
    environment:
      MYSQL_ROOT_PASSWORD: rootpass
      MYSQL_DATABASE: appdb
    volumes:
      - db_data:/var/lib/mysql             # 数据持久化，关键
    healthcheck:
      test: ["CMD", "mysqladmin", "ping", "-h", "localhost"]
      interval: 5s
      timeout: 3s
      retries: 10

volumes:
  db_data:
```

这里几个值得注意的点：

**`depends_on` 的短写法和长写法差别很大。** 短写法（`- db`）只保证“**先启动** db 容器”，不保证 MySQL 已经初始化完成 —— 所以后端常常报 `Connection refused`。长写法配 `condition: service_healthy` 才会**等到健康检查通过**。这是 Compose 使用中最高频的坑。

**`db_data` 必须在顶层 `volumes:` 里声明一次**，否则 Compose 会报错。这是“命名卷”和“绑定目录”的分界：写 `./xxx` 是绑定宿主机目录，写 `xxx` 是命名卷。

**服务之间用服务名通信**：api 里连数据库写 `DB_HOST: db`、端口 `3306`，不要写 `localhost`（那是容器自己），也不要写 IP。

---

## 六、常用命令（含英文原义）

|命令|英文|作用|
|---|---|---|
|`docker compose up -d`|**up** + **d**etached|后台拉起全部服务|
|`docker compose up`|up|前台运行，日志直接刷在终端，Ctrl+C 全停|
|`docker compose up -d --build`|build|改了 Dockerfile 后重建镜像再起|
|`docker compose down`|**down**（tear down 拆掉）|停止并删除容器和网络|
|`docker compose down -v`|**v**olume|连**数据卷一起删**，数据会丢|
|`docker compose down --rmi all`|**r**e**m**ove **i**mage|连镜像一起删|
|`docker compose ps`|**p**rocess **s**tatus|查看各服务状态和端口|
|`docker compose logs -f api`|**f**ollow|跟踪某个服务日志|
|`docker compose logs --tail=100`|tail|只看最后 100 行|
|`docker compose exec api sh`|**exec**ute|进入**运行中**的服务容器|
|`docker compose run --rm api npm test`|run|**新起一个一次性容器**跑命令，跑完删掉|
|`docker compose build`|build|只构建不启动|
|`docker compose restart api`|restart|只重启某个服务|
|`docker compose stop / start`||停止 / 启动（不删容器）|
|`docker compose config`|config|**校验并展开**合并后的最终配置，排错神器|
|`docker compose pull`|pull|拉取所有镜像的新版本|
|`docker compose ls`|**l**i**s**t|列出本机上所有 Compose 项目|
|`docker compose top`|top|看各服务里跑的进程|

几个使用习惯：

- **`up` 和 `down` 是天生对仗**（bring up / tear down），日常就围着这两个转。
- **改 `compose.yaml` 后**，`restart` 是**不生效的**（它只重启容器，不重新读取配置），必须 `docker compose up -d` 让它收敛到新状态。
- **`exec` 和 `run` 的区别**：`exec` 进已有容器，`run` 新开一个临时容器。装个调试工具用 `run --rm`，不会污染正在跑的容器。
- **配置合并了环境变量、多个 `-f` 文件后到底长什么样**，用 `docker compose config` 一眼看清，比自己猜快得多。

---

## 七、变量与 `.env`

Compose 支持在文件里写 `${变量}` 占位，值从同目录的 `.env` 自动加载：

```
services:
  db:
    image: mysql:${MYSQL_VERSION:-8}      # :- 后面是默认值
    environment:
      MYSQL_ROOT_PASSWORD: ${DB_PASSWORD}
```

新建 `.env`：

```
MYSQL_VERSION=8.0
DB_PASSWORD=rootpass
```

要注意区分两个容易混的东西：

- **`.env`** 是给 **Compose 自己**做变量替换用的（在宿主机上被读取）
- **`env_file:` 指定的文件** 是**注入到容器内部**做环境变量用的

两者位置和用途不同，别混。另外 `.env` 里放密码的话记得加进 `.gitignore`。

---

## 八、几个必踩的坑

1. **YAML 缩进必须用空格，不能用 Tab。** 一按 Tab 就报 `found character '\t' that cannot start any token`，这是 Compose 报错第一名。
2. **`ports` 的冒号方向**永远是「宿主机 : 容器」，且值要加引号 `"8080:80"`，否则 YAML 可能把 `80:80` 解析成六十进制数字。
3. **不要随便写 `container_name`**。写了就固定死了，导致**同一份文件无法同时起多套**（比如 dev 和 test 并行），也会让 `--scale` 扩容失效。Compose 默认的 `<项目名>-<服务名>-1` 命名更好。
4. **`down` 默认不删数据卷** —— 这既是保护也是陷阱。想彻底清干净要 `-v`，但数据库数据也会一起消失。
5. **项目名默认取目录名**。在 `chats` 这种目录下跑，项目名会很怪，用 `-p myapp` 或文件里写顶层 `name: myapp` 指定。
6. **改了代码不生效**：多半是代码被**打进了镜像**（用 `build` 的话），此时卷挂载也没用，需要 `up -d --build`；如果是 bind mount 挂载，则确认路径没写错。

---

## 九、上手练习建议

按这个顺序跑一遍，基本就通了：

1. 用第二节那个三行 YAML 起一个 nginx，访问 8080
2. 加 `volumes` 挂一个自己的 `index.html`，改成自己的内容，刷新页面看到效果
3. 加一个 `db` 服务，用 `docker compose exec db mysql -uroot -p` 进去看看数据库
4. `docker compose down` 再 `up -d`，验证数据还在（卷生效了）
5. 故意把 `depends_on` 写成短写法，观察后端启动时报的错，体会“等健康检查”的必要性

需要的话，我可以直接在你这台机器上把上面这套「nginx + node + mysql」的练习环境建出来，包含 `compose.yaml`、示例代码和一份操作说明，你跑起来就能改。要我做吗？