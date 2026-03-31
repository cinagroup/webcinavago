# SOAP 接口封装实现文档

## 概述

已完成 VirtualBox SOAP API 的 Go 语言封装，实现了与 phpVirtualBox 相同的功能。

## 文件结构

```
pkg/soap/
├── client.go              # SOAP 客户端基础实现
├── client_enhanced.go     # 增强版 SOAP 客户端（CallSOAP 方法）
├── vbox_types.go          # SOAP 类型定义（请求/响应）
├── vbox_wrapper.go        # IVirtualBox 接口封装
├── vbox_machine.go        # IMachine 接口封装
├── vbox_other.go          # IHost 等接口封装
├── vbox_interfaces.go     # ISession/IConsole/IDisplay/IProgress 等接口
├── vbox_enums.go          # 枚举类型定义
└── vbox_connector.go      # （已移至 internal/vbox/connector.go）
```

## 已实现接口

### IVirtualBox (vbox_wrapper.go)
- ✅ GetVersion - 获取 VirtualBox 版本
- ✅ GetVersionRev - 获取版本修订号
- ✅ GetAPIVersion - 获取 API 版本
- ✅ GetHost - 获取主机对象
- ✅ GetSystemProperties - 获取系统属性
- ✅ GetMachines - 获取所有虚拟机列表
- ✅ GetMachine - 通过 ID 获取虚拟机
- ✅ FindMachine - 通过名称查找虚拟机
- ✅ CreateMachine - 创建虚拟机
- ✅ OpenMachine - 打开虚拟机
- ✅ RegisterMachine - 注册虚拟机
- ✅ GetOSType - 获取操作系统类型
- ✅ GetOSTypes - 获取所有操作系统类型
- ✅ GetHardDisks - 获取所有硬盘
- ✅ GetDVDImages - 获取所有 DVD 镜像
- ✅ GetFloppyImages - 获取所有软盘镜像
- ✅ FindMedium - 查找存储介质
- ✅ CreateHardDisk - 创建硬盘
- ✅ CreateDVDImage - 创建 DVD 镜像
- ✅ CreateFloppyImage - 创建软盘镜像
- ✅ CloseMedium - 关闭存储介质
- ✅ CreateSession - 创建会话
- ✅ GetExtraData - 获取额外数据
- ✅ SetExtraData - 设置额外数据
- ✅ GetExtraDataKeys - 获取所有额外数据键
- ✅ ComposeMachineFilename - 组合虚拟机文件名
- ✅ GetMachineStates - 批量获取虚拟机状态
- ✅ CheckFirmwarePresent - 检查固件是否存在

### IMachine (vbox_machine.go)
- ✅ GetId - 获取虚拟机 ID
- ✅ GetName/SetName - 获取/设置名称
- ✅ GetDescription/SetDescription - 获取/设置描述
- ✅ GetState - 获取虚拟机状态
- ✅ GetStateChangeTime - 获取状态变化时间
- ✅ GetMemorySize/SetMemorySize - 获取/设置内存
- ✅ GetMemoryBalloonSize/SetMemoryBalloonSize - 内存气球
- ✅ GetPageFusionEnabled/SetPageFusionEnabled - Page Fusion
- ✅ GetCPUCount/SetCPUCount - CPU 数量
- ✅ GetCPUExecutionCap/SetCPUExecutionCap - CPU 执行上限
- ✅ GetCPUHotPluggingEnabled/SetCPUHotPluggingEnabled - CPU 热插拔
- ✅ GetVRAMSize/SetVRAMSize - 显存大小
- ✅ GetMonitorCount/SetMonitorCount - 显示器数量
- ✅ GetAccelerate3DEnabled/SetAccelerate3DEnabled - 3D 加速
- ✅ GetAccelerate2DVideoEnabled/SetAccelerate2DVideoEnabled - 2D 视频加速
- ✅ GetOSTypeId/SetOSTypeId - 操作系统类型
- ✅ GetGroups/SetGroups - 虚拟机组
- ✅ GetGuestAdditionsVersion - 客户机增强版本
- ✅ GetGuestAdditionsVersionStatus - 客户机增强版本状态
- ✅ GetGuestAdditionsRunLevel - 客户机增强运行级别
- ✅ GetGuestAdditionsSupportActive - 客户机增强支持状态
- ✅ LaunchVMProcess - 启动虚拟机进程
- ✅ PowerUp - 启动虚拟机
- ✅ PowerDown - 关闭虚拟机电源
- ✅ PowerButton - 按电源按钮
- ✅ SaveState - 保存虚拟机状态
- ✅ Pause - 暂停虚拟机
- ✅ Resume - 恢复虚拟机
- ✅ Reset - 重置虚拟机
- ✅ RequestPause - 请求暂停
- ✅ RequestHalt - 请求停止
- ✅ AcpiPowerButton - ACPI 电源按钮
- ✅ AcpiSleepButton - ACPI 睡眠按钮
- ✅ GetNetworkAdapter - 获取网络适配器
- ✅ GetStorageControllerByName - 按名称获取存储控制器
- ✅ GetStorageControllerByInstance - 按实例获取存储控制器
- ✅ AddStorageController - 添加存储控制器
- ✅ RemoveStorageController - 移除存储控制器
- ✅ GetSnapshot - 获取快照
- ✅ FindSnapshot - 查找快照
- ✅ GetSnapshotCount - 获取快照数量
- ✅ GetSnapshotSettings - 获取快照设置
- ✅ TakeSnapshot - 创建快照
- ✅ DeleteSnapshot - 删除快照
- ✅ DeleteSnapshotRange - 删除快照范围
- ✅ RestoreSnapshot - 恢复快照
- ✅ GetSettingsFilePath - 获取配置文件路径
- ✅ GetLogFolder - 获取日志文件夹
- ✅ GetCurrentStateModified - 获取当前状态是否修改
- ✅ GetAccessible - 获取虚拟机是否可访问

### IHost (vbox_other.go)
- ✅ GetMemorySize - 获取主机内存大小
- ✅ GetMemoryAvailable - 获取可用内存
- ✅ GetProcessorCount - 获取处理器数量
- ✅ GetProcessorSpeed - 获取处理器速度
- ✅ GetProcessorOnlineCoreCount - 在线核心数量
- ✅ GetProcessorDescription - 处理器描述
- ✅ GetProcessorFeature - 处理器特性
- ✅ GetOperatingSystem - 操作系统名称
- ✅ GetOSVersion - 操作系统版本
- ✅ GetArchitecture - 架构
- ✅ GetBootTime - 启动时间
- ✅ GetLastShutdownTime - 最后关闭时间
- ✅ GetForegroundProcess - 前台进程
- ✅ GetForegroundProcessName - 前台进程名称
- ✅ GetNetworkInterfaces - 网络接口列表
- ✅ GetHardDisks - 主机硬盘列表
- ✅ GetDVDDevices - DVD 设备列表
- ✅ GetFloppyDevices - 软盘设备列表
- ✅ GetUSBDevices - USB 设备列表
- ✅ GetUSBDeviceFilters - USB 设备过滤器
- ✅ CreateUSBDeviceFilter - 创建 USB 设备过滤器
- ✅ InsertUSBDeviceFilter - 插入 USB 设备过滤器
- ✅ RemoveUSBDeviceFilter - 移除 USB 设备过滤器
- ✅ UpdateUSBDeviceFilters - 更新 USB 设备过滤器
- ✅ GetSerialPorts - 串口列表
- ✅ GetParallelPorts - 并口列表
- ✅ GetAudioInputs - 音频输入列表
- ✅ GetAudioOutputs - 音频输出列表
- ✅ GetPCIAddress - PCI 地址
- ✅ GetPCIDevices - PCI 设备列表
- ✅ GetPCIDevicePlug - PCI 设备插拔信息
- ✅ FindUSBDevice - 查找 USB 设备
- ✅ FindUSBDeviceByFilters - 通过过滤器查找 USB 设备
- ✅ GetPerformanceCollector - 性能收集器
- ✅ GetDHCPServers - DHCP 服务器列表
- ✅ CreateDHCPServer - 创建 DHCP 服务器
- ✅ RemoveDHCPServer - 移除 DHCP 服务器
- ✅ GetGraphicsAdapters - 图形适配器列表
- ✅ GetGuestAdditionsISO - 客户机增强 ISO 路径
- ✅ GetNumaNodes - NUMA 节点列表
- ✅ GetVideoCaptureDevices - 视频捕捉设备
- ✅ GetWebCamDevices - 网络摄像头设备
- ✅ GetRawPCIDevices - 原始 PCI 设备
- ✅ CanAttachRawPCIDevices - 检查是否可附加 PCI 设备

### ISession (vbox_interfaces.go)
- ✅ GetState - 获取会话状态
- ✅ GetType - 获取会话类型
- ✅ GetName/SetName - 获取/设置会话名称
- ✅ GetMachine - 获取会话关联的虚拟机
- ✅ GetConsole - 获取会话控制台
- ✅ UnlockMachine - 解锁虚拟机

### IConsole (vbox_interfaces.go)
- ✅ GetSession - 获取控制台会话
- ✅ GetMachine - 获取控制台虚拟机
- ✅ GetState - 获取控制台状态
- ✅ GetPowerUPCount - 获取启动次数
- ✅ GetStartTime - 获取启动时间
- ✅ GetDisplay - 获取显示对象
- ✅ GetMouse - 获取鼠标对象
- ✅ GetKeyboard - 获取键盘对象
- ✅ GetDebugger - 获取调试器对象
- ✅ GetUSBDevices - 获取 USB 设备列表
- ✅ GetAttachedUSBDevices - 获取已连接 USB 设备
- ✅ AttachUSBDevice - 连接 USB 设备
- ✅ DetachUSBDevice - 断开 USB 设备
- ✅ GetGuest - 获取客户机对象
- ✅ GetRemoteDisplayServer - 获取远程显示服务器

### IDisplay (vbox_interfaces.go)
- ✅ GetScreenResolution - 获取屏幕分辨率
- ✅ SetVideoModeHint - 设置视频模式提示
- ✅ GetVideoModeHint - 获取视频模式提示
- ✅ TakeScreenShot - 截取屏幕截图
- ✅ NotifyScaleFactorChange - 通知缩放因子变化
- ✅ NotifyHiDPIOutputPolicyChange - 通知 HiDPI 策略变化
- ✅ InvalidateAndUpdate - 无效化并更新
- ✅ InvalidateAndUpdateScreen - 无效化并更新屏幕
- ✅ GetVisibleAreaResolution - 获取可见区域分辨率
- ✅ SetVisibleAreaResolution - 设置可见区域分辨率
- ✅ GetScreenCount - 获取屏幕数量
- ✅ ReconfigureVM - 重新配置虚拟机

### IProgress (vbox_interfaces.go)
- ✅ GetPercentComplete - 获取完成百分比
- ✅ GetCompleted - 获取是否完成
- ✅ GetCancel - 获取是否取消
- ✅ SetCancel - 设置取消标志
- ✅ GetResultCode - 获取结果码
- ✅ GetErrorInfo - 获取错误信息
- ✅ GetDescription - 获取描述
- ✅ GetOperation - 获取当前操作
- ✅ GetOperationCount - 获取操作总数
- ✅ GetOperationDescription - 获取操作描述
- ✅ GetTimeRemaining - 获取剩余时间
- ✅ GetTimeElapsed - 获取已用时间
- ✅ WaitForCompletion - 等待完成
- ✅ WaitForRemoteCompletion - 等待远程完成

### ISnapshot (vbox_interfaces.go)
- ✅ GetId - 获取快照 ID
- ✅ GetName/SetName - 获取/设置快照名称
- ✅ GetDescription/SetDescription - 获取/设置快照描述
- ✅ GetTimeStamp - 获取快照时间戳
- ✅ GetOnline - 获取是否在线快照
- ✅ GetChildren - 获取子快照列表
- ✅ GetMachine - 获取快照对应的虚拟机

## 枚举类型 (vbox_enums.go)

已实现以下枚举：

- MachineState - 虚拟机状态（19 种状态）
- SessionState - 会话状态
- DeviceType - 设备类型
- MediumType - 存储介质类型
- NetworkAttachmentType - 网络连接类型
- NetworkAdapterType - 网络适配器类型
- StorageBus - 存储总线类型
- StorageControllerType - 存储控制器类型
- FirmwareType - 固件类型
- KeyboardHIDType - 键盘 HID 类型
- PointingHIDType - 指针 HID 类型
- ChipsetType - 芯片组类型
- AudioControllerType - 音频控制器类型
- AudioCodecType - 音频编解码器类型
- AudioDriverType - 音频驱动类型
- ParavirtProvider - 半虚拟化提供者
- BiosBootMenuMode - BIOS 启动菜单模式
- GuestAdditionsRunLevel - 客户机增强运行级别
- AdditionsFacilityType - 增强设施类型
- CloneMode - 克隆模式
- 等等...

## 使用示例

```go
package main

import (
    "context"
    "fmt"
    "log"
    "time"

    "github.com/go-virtualbox-web/pkg/soap"
)

func main() {
    // 创建 SOAP 客户端
    client := soap.NewClient("http://127.0.0.1:18083/", "vbox", "pass")

    ctx := context.Background()

    // 连接到 VirtualBox
    vbox, err := client.Connect(ctx)
    if err != nil {
        log.Fatal(err)
    }

    // 获取版本信息
    version, revision, apiVersion, err := client.GetVersion(ctx)
    if err != nil {
        log.Fatal(err)
    }
    fmt.Printf("VirtualBox %s %s (API %s)\n", version, revision, apiVersion)

    // 获取所有虚拟机
    machines, err := vbox.GetMachines(ctx)
    if err != nil {
        log.Fatal(err)
    }

    for _, machine := range machines {
        // 获取虚拟机信息
        id, _ := machine.GetId(ctx)
        name, _ := machine.GetName(ctx)
        state, _ := machine.GetState(ctx)
        memory, _ := machine.GetMemorySize(ctx)

        fmt.Printf("VM: %s (%s) - State: %s, Memory: %dMB\n",
            name, id, state.String(), memory)
    }

    // 获取主机信息
    host, err := vbox.GetHost(ctx)
    if err != nil {
        log.Fatal(err)
    }

    memSize, _ := host.GetMemorySize(ctx)
    cpuCount, _ := host.GetProcessorCount(ctx)
    osName, _ := host.GetOperatingSystem(ctx)

    fmt.Printf("Host: %s, CPUs: %d, Memory: %d bytes\n",
        osName, cpuCount, memSize)
}
```

## 与 internal/vbox/connector.go 的集成

`connector.go` 使用 SOAP 封装提供高层业务逻辑：

```go
// 创建连接器
conn, err := vbox.NewConnector(cfg, logger)

// 获取虚拟机列表
vms, err := conn.GetMachines(ctx)

// 启动虚拟机
err = conn.StartMachine(ctx, vmID)

// 创建快照
snapshot, err := conn.TakeSnapshot(ctx, vmID, "snapshot-name", "description")
```

## 待实现功能

以下功能需要进一步完善：

1. **错误处理增强**
   - [ ] 统一的错误类型定义
   - [ ] 错误码映射
   - [ ] 重试机制

2. **性能优化**
   - [ ] 连接池
   - [ ] 请求缓存
   - [ ] 批量操作

3. **高级功能**
   - [ ] 事件监听（IEventSource）
   - [ ] 未attended 安装
   - [ ] 云集成
   - [ ] VRDE 远程桌面

4. **测试**
   - [ ] 单元测试
   - [ ] 集成测试
   - [ ] 性能测试

## 注意事项

1. **SOAP 调用开销**: 每次 SOAP 调用都有网络开销，建议批量操作
2. **会话管理**: 长时间操作需要管理 ISession 生命周期
3. **权限**: vboxwebsrv 需要正确的用户权限
4. **版本兼容**: 不同 VirtualBox 版本的 API 可能有差异

## 参考资料

- [VirtualBox SDK](https://www.virtualbox.org/sdkref/)
- [VirtualBox SOAP API](https://www.virtualbox.org/manual/ch12.html#vboxwebsrv)
- [phpVirtualBox 源码](https://github.com/phpvirtualbox/phpvirtualbox)

---

**最后更新:** 2026-03-31
**版本:** 0.1.0
