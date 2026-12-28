# PixelPaw

Windows 64 位像素桌宠。把自己的 Minecraft Java 版皮肤拖到小人身上，它会跟着鼠标转头、敲键盘，闲下来还会趴着睡觉。无需安装游戏模组。

## 开始使用

1. 下载 [V15 Windows 压缩包](https://github.com/Nwine517/PixelPaw/releases/download/v15/Paw15.zip)，解压到可写文件夹，运行 PixelPaw.exe。程序没有数字签名，Windows 可能提示未知发布者。
2. 拖入 64×64 PNG 皮肤，支持双层皮肤。右键调整朝向、键鼠配色、帧率和摸鱼时间。
3. 锁定后鼠标可穿透，在小锁上双击右键解锁。

默认全局显示键位，直播时可能暴露输入。输入敏感信息前按 Ctrl+Alt+F10，确认出现橙色暂停标志。再次按下恢复。

## 直播

右键选择「直播输出 → 后台绿幕窗口」，用窗口捕获选择 PixelPaw Live，抠掉绿色背景。保持采集窗口开启，避免最小化。移出屏幕后若采集停顿，请移回。详见[使用说明](PixelPaw.txt)。

V15 增加光标位移备用判断，并保留切换窗口时的鼠标点击。尚未在抖音直播伴侣实机验证。

## 从源码构建

使用 Go 1.19 或更高版本，在 Linux 上运行

```sh
go test ./...
GOOS=windows GOARCH=amd64 go build -trimpath -ldflags="-H windowsgui" -o PixelPaw.exe .
```
