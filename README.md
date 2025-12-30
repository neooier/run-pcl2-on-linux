## 1. 为什么?

让你在 Linux 上运行 PCL2 程序。(多么有趣的事情啊！

### 为什么不能直接运行?

PCL2 是一款基于 .NET 4.6.2 的程序, 仅能在 windows 下运行, 但借助 wine 我们得以使其在 linux 上运行

## 2. 安装依赖

- wine 11 及以上版本(更低版本的 wine 无法正常运行)
- winetricks (用于安装 .NET 4.8 与字体组件)
- dotnet48
- Go (用于构建 java-forward)

## 3. 安装字体 (winetricks)

Wine 默认字体不全, 建议用 winetricks 安装常用字体以避免界面乱码/排版异常:

```bash
WINEPREFIX=~/.wine winetricks -q corefonts gdiplus riched20
# 中文字体:
WINEPREFIX=~/.wine winetricks -q cjkfonts wenquanyi
```

按需替换 `~/.wine` 为你的 Wine 前缀路径。

## 4. 对 PCL2 进行 patch

PCL2 是针对 windows 的 Minecraft 启动器,其参数在 linux 下无法正常运行, 我们需要对其进行 patch。

运行以下命令对 PCL2 进行 patch, 生成 `PCL2-patched.exe`:

```bash
cd patcher
dotnet run -- patch PCL2.exe PCL2-patched.exe
```

## 5. 构建 java-forward

java-forward 会提供伪装的 `java.exe/javaw.exe/javac.exe`, 并将 PCL2 的调用转发到 Linux 下实际的 JDK。

```bash
cd java-forward
make client-windows   # 生成 java.exe/javaw.exe/javac.exe
make server           # 生成转发服务器
```

构建产物位于 `java-forward/dist/`:

- `java.exe`/`javaw.exe`/`javac.exe`: 放入 wine 前缀供 PCL2 调用
- `server`: Linux 侧转发服务

## 6. 配置 java (wine 环境)

- 将 `java-forward/dist` 里的 `java.exe`/`javaw.exe`/`javac.exe` 复制到 wine 前缀中, 例如 `~/.wine/drive_c/java-forward/` 或 `~/.wine/drive_c/windows/system32`。
- 确保 PCL2 在 wine 中能找到这些文件 (放到 PATH 前列或直接在 PCL2 设置里指定该目录)。
- Linux 侧仍需有可用的 JDK, 可按需设置 `JAVA_HOME`, 如:
  ```bash
  export JAVA_HOME=$(dirname $(dirname $(readlink -f $(which java))))
  ```

## 7. 启动顺序

1. 在 Linux 上先启动转发服务:
   ```bash
   ./java-forward/dist/server
   ```
2. 在 wine 中启动已 patch 的 PCL2:
   ```bash
   WINEPREFIX=~/.wine wine PCL2-patched.exe
   ```

未先运行 `java-forward` 的 server 时, wine 下的 `PCL2-patched.exe` 将无法找到可用的 Java。

## 8. 额外内容

如果你发现 `PCL2-patched.exe` 启动之后闪烁,那么运行 `winetricks -q dxvk` 也许能修好
