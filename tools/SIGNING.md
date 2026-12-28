# PixelPaw Windows 本地签名工具

此脚本用于在自己的 Windows 电脑生成本地开发签名证书，签名现有的 PixelPaw.exe。不修改桌宠功能，不关闭系统防护。

## 操作
1. 把 tools/sign-local.ps1 放到解压的 PixelPaw.exe 旁边。
2. 电脑需要安装微软 Windows SDK 的 Signing Tools for Desktop Apps（含 signtool.exe）。
3. 在该目录打开 PowerShell，运行：
```powershell
powershell.exe -NoProfile -ExecutionPolicy Bypass -File .\sign-local.ps1 -ExePath .\PixelPaw.exe
```
默认只创建个人证书并签名。仅在你自己的电脑上，可选择信任生成的证书：
```powershell
powershell.exe -NoProfile -ExecutionPolicy Bypass -File .\sign-local.ps1 -ExePath .\PixelPaw.exe -TrustForCurrentUser
```
该选项会将证书加入当前用户的受信任根证书和受信任发布者；只有你理解并信任这个证书时才使用。切勿分享私钥。

运行 `Get-AuthenticodeSignature .\PixelPaw.exe | Format-List Status,SignerCertificate` 查看签名。

**限制**：自签名无法建立 SmartScreen 应用信誉，仍可能弹出提示。给朋友分发，应考虑可信签名证书或受信任的发行渠道。签名会修改 EXE 的 SHA256，原 SHA256.txt 将不再与签名后的 EXE 相符。