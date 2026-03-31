package soap

// MachineState 虚拟机状态枚举
type MachineState int32

const (
	MachineStateNull              MachineState = 0
	MachineStatePoweredOff        MachineState = 1
	MachineStateSaved             MachineState = 2
	MachineStateTeleported        MachineState = 3
	MachineStateAborted           MachineState = 4
	MachineStateAcpiShutdown      MachineState = 5
	MachineStateDeleting          MachineState = 6
	MachineStateRunning           MachineState = 7
	MachineStatePaused            MachineState = 8
	MachineStateStuck             MachineState = 9
	MachineStateTeleporting       MachineState = 10
	MachineStateLiveSnapshotting  MachineState = 11
	MachineStateStarting          MachineState = 12
	MachineStateStopping          MachineState = 13
	MachineStateSaving            MachineState = 14
	MachineStateRestoring         MachineState = 15
	MachineStateTeleportedPaused  MachineState = 16
	MachineStateOnlineSnapshotting MachineState = 17
	MachineStateBugCheck          MachineState = 18
)

// String 返回状态的字符串表示
func (m MachineState) String() string {
	switch m {
	case MachineStateNull:
		return "Null"
	case MachineStatePoweredOff:
		return "PoweredOff"
	case MachineStateSaved:
		return "Saved"
	case MachineStateTeleported:
		return "Teleported"
	case MachineStateAborted:
		return "Aborted"
	case MachineStateAcpiShutdown:
		return "AcpiShutdown"
	case MachineStateDeleting:
		return "Deleting"
	case MachineStateRunning:
		return "Running"
	case MachineStatePaused:
		return "Paused"
	case MachineStateStuck:
		return "Stuck"
	case MachineStateTeleporting:
		return "Teleporting"
	case MachineStateLiveSnapshotting:
		return "LiveSnapshotting"
	case MachineStateStarting:
		return "Starting"
	case MachineStateStopping:
		return "Stopping"
	case MachineStateSaving:
		return "Saving"
	case MachineStateRestoring:
		return "Restoring"
	case MachineStateTeleportedPaused:
		return "TeleportedPaused"
	case MachineStateOnlineSnapshotting:
		return "OnlineSnapshotting"
	case MachineStateBugCheck:
		return "BugCheck"
	default:
		return "Unknown"
	}
}

// SessionState 会话状态枚举
type SessionState int32

const (
	SessionStateNull           SessionState = 0
	SessionStateUnlocked       SessionState = 1
	SessionStateLocked         SessionState = 2
	SessionStateSpawning       SessionState = 3
	SessionStateUnlocking      SessionState = 4
)

func (s SessionState) String() string {
	switch s {
	case SessionStateNull:
		return "Null"
	case SessionStateUnlocked:
		return "Unlocked"
	case SessionStateLocked:
		return "Locked"
	case SessionStateSpawning:
		return "Spawning"
	case SessionStateUnlocking:
		return "Unlocking"
	default:
		return "Unknown"
	}
}

// DeviceType 设备类型枚举
type DeviceType int32

const (
	DeviceTypeNull         DeviceType = 0
	DeviceTypeFloppy       DeviceType = 1
	DeviceTypeDVD          DeviceType = 2
	DeviceTypeHardDisk     DeviceType = 3
	DeviceTypeNetwork      DeviceType = 4
	DeviceTypeUSB          DeviceType = 5
	DeviceTypeSharedFolder DeviceType = 6
	DeviceTypeGraphics3D   DeviceType = 7
	DeviceTypeAudioIn      DeviceType = 8
	DeviceTypeAudioOut     DeviceType = 9
	DeviceTypeTPM          DeviceType = 10
)

// MediumType 存储介质类型枚举
type MediumType int32

const (
	MediumTypeNull        MediumType = 0
	MediumTypeNormal      MediumType = 1
	MediumTypeImmutable   MediumType = 2
	MediumTypeWritethrough MediumType = 3
	MediumTypeShareable   MediumType = 4
	MediumTypeMultiattach MediumType = 5
	MediumTypeReadOnly    MediumType = 6
)

func (m MediumType) String() string {
	switch m {
	case MediumTypeNull:
		return "Null"
	case MediumTypeNormal:
		return "Normal"
	case MediumTypeImmutable:
		return "Immutable"
	case MediumTypeWritethrough:
		return "Writethrough"
	case MediumTypeShareable:
		return "Shareable"
	case MediumTypeMultiattach:
		return "Multiattach"
	case MediumTypeReadOnly:
		return "ReadOnly"
	default:
		return "Unknown"
	}
}

// NetworkAttachmentType 网络连接类型枚举
type NetworkAttachmentType int32

const (
	NetworkAttachmentTypeNull       NetworkAttachmentType = 0
	NetworkAttachmentTypeNAT        NetworkAttachmentType = 1
	NetworkAttachmentTypeBridged    NetworkAttachmentType = 2
	NetworkAttachmentTypeInternal   NetworkAttachmentType = 3
	NetworkAttachmentTypeGeneric    NetworkAttachmentType = 4
	NetworkAttachmentTypeNATNetwork NetworkAttachmentType = 5
	NetworkAttachmentTypeCloud      NetworkAttachmentType = 6
	NetworkAttachmentTypeHostOnly   NetworkAttachmentType = 7
)

func (n NetworkAttachmentType) String() string {
	switch n {
	case NetworkAttachmentTypeNull:
		return "Null"
	case NetworkAttachmentTypeNAT:
		return "NAT"
	case NetworkAttachmentTypeBridged:
		return "Bridged"
	case NetworkAttachmentTypeInternal:
		return "Internal"
	case NetworkAttachmentTypeGeneric:
		return "Generic"
	case NetworkAttachmentTypeNATNetwork:
		return "NATNetwork"
	case NetworkAttachmentTypeCloud:
		return "Cloud"
	case NetworkAttachmentTypeHostOnly:
		return "HostOnly"
	default:
		return "Unknown"
	}
}

// NetworkAdapterType 网络适配器类型枚举
type NetworkAdapterType int32

const (
	NetworkAdapterTypeNull               NetworkAdapterType = 0
	NetworkAdapterTypeAm79C970A          NetworkAdapterType = 1
	NetworkAdapterTypeAm79C973           NetworkAdapterType = 2
	NetworkAdapterTypeI82540EM           NetworkAdapterType = 3
	NetworkAdapterTypeI82543GC           NetworkAdapterType = 4
	NetworkAdapterTypeI82545EM           NetworkAdapterType = 5
	NetworkAdapterTypeVirtio             NetworkAdapterType = 6
	NetworkAdapterTypeAm79C970A_MTU      NetworkAdapterType = 7
	NetworkAdapterTypeNE2000             NetworkAdapterType = 8
	NetworkAdapterTypeNE1000             NetworkAdapterType = 9
	NetworkAdapterTypePCNet32            NetworkAdapterType = 10
	NetworkAdapterTypeE1000              NetworkAdapterType = 11
	NetworkAdapterTypeE1000E             NetworkAdapterType = 12
	NetworkAdapterTypeVmxnet3            NetworkAdapterType = 13
)

// StorageBus 存储总线类型枚举
type StorageBus int32

const (
	StorageBusNull     StorageBus = 0
	StorageBusIDE      StorageBus = 1
	StorageBusSATA     StorageBus = 2
	StorageBusSCSI     StorageBus = 3
	StorageBusFloppy   StorageBus = 4
	StorageBusSAS      StorageBus = 5
	StorageBusUSB      StorageBus = 6
	StorageBusPCIe     StorageBus = 7
)

// StorageControllerType 存储控制器类型枚举
type StorageControllerType int32

const (
	StorageControllerTypeNull                StorageControllerType = 0
	StorageControllerTypeLsiLogic            StorageControllerType = 1
	StorageControllerTypeBusLogic            StorageControllerType = 2
	StorageControllerTypeIntelAhci           StorageControllerType = 3
	StorageControllerTypePIIX3               StorageControllerType = 4
	StorageControllerTypePIIX4               StorageControllerType = 5
	StorageControllerTypeICH6                StorageControllerType = 6
	StorageControllerTypeI82078              StorageControllerType = 7
	StorageControllerTypeLsiLogicSas         StorageControllerType = 8
	StorageControllerTypeUSB                 StorageControllerType = 9
	StorageControllerTypeNVMe                StorageControllerType = 10
	StorageControllerTypeVirtioSCSI          StorageControllerType = 11
	StorageControllerTypeVirtioNVMe          StorageControllerType = 12
)

// FirmwareType 固件类型枚举
type FirmwareType int32

const (
	FirmwareTypeNull  FirmwareType = 0
	FirmwareTypeBios  FirmwareType = 1
	FirmwareTypeEfi   FirmwareType = 2
	FirmwareTypeEfi32 FirmwareType = 3
	FirmwareTypeEfi64 FirmwareType = 4
	FirmwareTypeEfiDual FirmwareType = 5
)

// KeyboardHIDType 键盘 HID 类型枚举
type KeyboardHIDType int32

const (
	KeyboardHIDTypeNull           KeyboardHIDType = 0
	KeyboardHIDTypePS2Keyboard    KeyboardHIDType = 1
	KeyboardHIDTypeUSBKeyboard    KeyboardHIDType = 2
	KeyboardHIDTypeComboKeyboard  KeyboardHIDType = 3
)

// PointingHIDType 指针 HID 类型枚举
type PointingHIDType int32

const (
	PointingHIDTypeNull            PointingHIDType = 0
	PointingHIDTypePS2Mouse        PointingHIDType = 1
	PointingHIDTypeUSBMouse        PointingHIDType = 2
	PointingHIDTypePS2MouseBall    PointingHIDType = 3
	PointingHIDTypeUSBTablet       PointingHIDType = 4
	PointingHIDTypeComboMouse      PointingHIDType = 5
	PointingHIDTypeUSBMultiTouch   PointingHIDType = 6
)

// ChipsetType 芯片组类型枚举
type ChipsetType int32

const (
	ChipsetTypeNull    ChipsetType = 0
	ChipsetTypePIIX3   ChipsetType = 1
	ChipsetTypeICH9    ChipsetType = 2
	ChipsetTypeVirtio  ChipsetType = 3
)

// AudioControllerType 音频控制器类型枚举
type AudioControllerType int32

const (
	AudioControllerTypeNull        AudioControllerType = 0
	AudioControllerTypeAC97        AudioControllerType = 1
	AudioControllerTypeHDA         AudioControllerType = 2
	AudioControllerTypeSB16        AudioControllerType = 3
)

// AudioCodecType 音频编解码器类型枚举
type AudioCodecType int32

const (
	AudioCodecTypeNull       AudioCodecType = 0
	AudioCodecTypeAD1980     AudioCodecType = 1
	AudioCodecTypeSTAC9700   AudioCodecType = 2
	AudioCodecTypeSTAC9221   AudioCodecType = 3
	AudioCodecTypeHDA        AudioCodecType = 4
)

// AudioDriverType 音频驱动类型枚举
type AudioDriverType int32

const (
	AudioDriverTypeNull       AudioDriverType = 0
	AudioDriverTypeDefault    AudioDriverType = 1
	AudioDriverTypeNone       AudioDriverType = 2
	AudioDriverTypeOSS        AudioDriverType = 3
	AudioDriverTypeALSA       AudioDriverType = 4
	AudioDriverTypePulse      AudioDriverType = 5
	AudioDriverTypeCoreAudio  AudioDriverType = 6
	AudioDriverTypeMMPM       AudioDriverType = 7
	AudioDriverTypeDirectSound AudioDriverType = 8
	AudioDriverTypeWASAudio   AudioDriverType = 9
	AudioDriverTypeSolAudio   AudioDriverType = 10
)

// AudioOutputSource 音频输出源枚举
type AudioOutputSource int32

const (
	AudioOutputSourceNull      AudioOutputSource = 0
	AudioOutputSourceFront     AudioOutputSource = 1
	AudioOutputSourceHeadset   AudioOutputSource = 2
)

// AudioInputSource 音频输入源枚举
type AudioInputSource int32

const (
	AudioInputSourceNull       AudioInputSource = 0
	AudioInputSourceFront      AudioInputSource = 1
	AudioInputSourceHeadset    AudioInputSource = 2
)

// ParavirtProvider 半虚拟化提供者枚举
type ParavirtProvider int32

const (
	ParavirtProviderNull       ParavirtProvider = 0
	ParavirtProviderDefault    ParavirtProvider = 1
	ParavirtProviderLegacy     ParavirtProvider = 2
	ParavirtProviderMinimal    ParavirtProvider = 3
	ParavirtProviderHyperV     ParavirtProvider = 4
	ParavirtProviderKVM        ParavirtProvider = 5
	ParavirtProviderNone       ParavirtProvider = 6
)

// BiosBootMenuMode BIOS 启动菜单模式枚举
type BiosBootMenuMode int32

const (
	BiosBootMenuModeDisabled       BiosBootMenuMode = 0
	BiosBootMenuModeMenuOnly       BiosBootMenuMode = 1
	BiosBootMenuModeMessageAndMenu BiosBootMenuMode = 2
)

// ProcessorFeature 处理器特性枚举
type ProcessorFeature string

const (
	ProcessorFeatureHWVirtEx      ProcessorFeature = "hwvirtex"
	ProcessorFeatureNestedPaging  ProcessorFeature = "nestedpaging"
	ProcessorFeatureLargePages    ProcessorFeature = "largepages"
	ProcessorFeatureForce         ProcessorFeature = "force"
	ProcessorFeatureVirtVmsaveVmload ProcessorFeature = "virtvmsavevmload"
)

// GuestAdditionsRunLevel 客户机增强运行级别枚举
type GuestAdditionsRunLevel int32

const (
	GuestAdditionsRunLevel_None     GuestAdditionsRunLevel = 0
	GuestAdditionsRunLevel_User     GuestAdditionsRunLevel = 1
	GuestAdditionsRunLevel_Driver   GuestAdditionsRunLevel = 2
	GuestAdditionsRunLevel_System   GuestAdditionsRunLevel = 3
	GuestAdditionsRunLevel_Security GuestAdditionsRunLevel = 4
)

// AdditionsRunLevelType 增强运行级别类型（别名）
type AdditionsRunLevelType = GuestAdditionsRunLevel

// AdditionsFacilityType 增强设施类型枚举
type AdditionsFacilityType int32

const (
	AdditionsFacilityType_None           AdditionsFacilityType = 0
	AdditionsFacilityType_VBoxService    AdditionsFacilityType = 20
	AdditionsFacilityType_VBoxTray       AdditionsFacilityType = 30
	AdditionsFacilityType_Seamless       AdditionsFacilityType = 900
	AdditionsFacilityType_Graphics       AdditionsFacilityType = 901
	AdditionsFacilityType_Monitor        AdditionsFacilityType = 903
	AdditionsFacilityType_VBoxClient     AdditionsFacilityType = 904
	AdditionsFacilityType_DragAndDrop    AdditionsFacilityType = 905
)

// AdditionsFacilityStatus 增强设施状态枚举
type AdditionsFacilityStatus int32

const (
	AdditionsFacilityStatus_Inactive  AdditionsFacilityStatus = 0
	AdditionsFacilityType_Paused      AdditionsFacilityStatus = 1
	AdditionsFacilityStatus_Starting  AdditionsFacilityStatus = 10
	AdditionsFacilityStatus_Running   AdditionsFacilityStatus = 100
	AdditionsFacilityStatus_Stopping  AdditionsFacilityStatus = 110
	AdditionsFacilityStatus_NotAvailable AdditionsFacilityStatus = 800
	AdditionsFacilityStatus_Error     AdditionsFacilityStatus = 900
)

// AdditionsUpdateFlag 增强更新标志枚举
type AdditionsUpdateFlag int32

const (
	AdditionsUpdateFlag_None         AdditionsUpdateFlag = 0
	AdditionsUpdateFlag_WaitForUpdateStartOnly AdditionsUpdateFlag = 1
)

// Reason 原因枚举
type Reason int32

const (
	Reason_Unspecified     Reason = 0
	Reason_HostSuspend     Reason = 1
	Reason_HostResume      Reason = 2
	Reason_HostBatteryLow  Reason = 3
	Reason_HostShutdown    Reason = 4
	Reason_DeviceRemoval   Reason = 5
	Reason_HostCPUStatus   Reason = 6
	Reason_HostMemoryStatus Reason = 7
	Reason_HostNetworkStatus Reason = 8
	Reason_HostStorageStatus Reason = 9
	Reason_HostPowerStatus Reason = 10
	Reason_HostBatteryStatus Reason = 11
	Reason_HostTemperatureStatus Reason = 12
)

// CPUStatus CPU 状态枚举
type CPUStatus int32

const (
	CPUStatus_NotInUse  CPUStatus = 0
	CPUStatus_Enabled   CPUStatus = 1
	CPUStatus_Disabled  CPUStatus = 2
)

// CPUHotPlugEventType CPU 热插拔事件类型枚举
type CPUHotPlugEventType int32

const (
	CPUHotPlugEventType_Null         CPUHotPlugEventType = 0
	CPUHotPlugEventType_CPUPlugged   CPUHotPlugEventType = 1
	CPUHotPlugEventType_CPUUnplugged CPUHotPlugEventType = 2
	CPUHotPlugEventType_CPUHotPlugged CPUHotPlugEventType = 3
	CPUHotPlugEventType_CPUHotUnplugged CPUHotPlugEventType = 4
)

// CloneMode 克隆模式枚举
type CloneMode int32

const (
	CloneMode_MachineState    CloneMode = 0
	CloneMode_MachineAndChildStates CloneMode = 1
	CloneMode_AllStates       CloneMode = 2
)

// CloneOptions 克隆选项枚举
type CloneOptions int32

const (
	CloneOptions_None          CloneOptions = 0
	CloneOptions_Link          CloneOptions = 1
	CloneOptions_Snapshot      CloneOptions = 2
	CloneOptions_AllSnapshots  CloneOptions = 4
)

// ImportOptions 导入选项枚举
type ImportOptions int32

const (
	ImportOptions_None         ImportOptions = 0
	ImportOptions_KeepAllMACs  ImportOptions = 1
	ImportOptions_KeepNATMACs  ImportOptions = 2
	ImportOptions_ImportToVDI  ImportOptions = 4
)

// ExportOptions 导出选项枚举
type ExportOptions int32

const (
	ExportOptions_None         ExportOptions = 0
	ExportOptions_CreateManifest ExportOptions = 1
	ExportOptions_ExportDVDImages ExportOptions = 2
	ExportOptions_ExportDiskImages ExportOptions = 4
)

// VirtualSystemDescriptionType 虚拟系统描述类型枚举
type VirtualSystemDescriptionType int32

const (
	VirtualSystemDescriptionType_Ignore         VirtualSystemDescriptionType = 0
	VirtualSystemDescriptionType_OS             VirtualSystemDescriptionType = 1
	VirtualSystemDescriptionType_Name           VirtualSystemDescriptionType = 2
	VirtualSystemDescriptionType_Product        VirtualSystemDescriptionType = 3
	VirtualSystemDescriptionType_Vendor         VirtualSystemDescriptionType = 4
	VirtualSystemDescriptionType_Version        VirtualSystemDescriptionType = 5
	VirtualSystemDescriptionType_ProductUrl     VirtualSystemDescriptionType = 6
	VirtualSystemDescriptionType_VendorUrl      VirtualSystemDescriptionType = 7
	VirtualSystemDescriptionType_Description    VirtualSystemDescriptionType = 8
	VirtualSystemDescriptionType_License        VirtualSystemDescriptionType = 9
	VirtualSystemDescriptionType_Miscellaneous  VirtualSystemDescriptionType = 10
	VirtualSystemDescriptionType_CPU            VirtualSystemDescriptionType = 11
	VirtualSystemDescriptionType_Memory         VirtualSystemDescriptionType = 12
	VirtualSystemDescriptionType_HardDiskControllerIDE VirtualSystemDescriptionType = 13
	VirtualSystemDescriptionType_HardDiskControllerSATA VirtualSystemDescriptionType = 14
	VirtualSystemDescriptionType_HardDiskControllerSCSI VirtualSystemDescriptionType = 15
	VirtualSystemDescriptionType_HardDiskControllerSAS VirtualSystemDescriptionType = 16
	VirtualSystemDescriptionType_HardDiskImage  VirtualSystemDescriptionType = 17
	VirtualSystemDescriptionType_Floppy         VirtualSystemDescriptionType = 18
	VirtualSystemDescriptionType_CDROM          VirtualSystemDescriptionType = 19
	VirtualSystemDescriptionType_NetworkAdapter VirtualSystemDescriptionType = 20
	VirtualSystemDescriptionType_USBController  VirtualSystemDescriptionType = 21
	VirtualSystemDescriptionType_SoundCard      VirtualSystemDescriptionType = 22
	VirtualSystemDescriptionType_BootOrder      VirtualSystemDescriptionType = 23
	VirtualSystemDescriptionType_SerialPort     VirtualSystemDescriptionType = 24
	VirtualSystemDescriptionType_ParallelPort   VirtualSystemDescriptionType = 25
	VirtualSystemDescriptionType_USBPort        VirtualSystemDescriptionType = 26
	VirtualSystemDescriptionType_Screen         VirtualSystemDescriptionType = 27
	VirtualSystemDescriptionType_Keyboard       VirtualSystemDescriptionType = 28
	VirtualSystemDescriptionType_Pointing       VirtualSystemDescriptionType = 29
	VirtualSystemDescriptionType_RTC            VirtualSystemDescriptionType = 30
	VirtualSystemDescriptionType_PCIDevice      VirtualSystemDescriptionType = 31
	VirtualSystemDescriptionType_SerialPortHost VirtualSystemDescriptionType = 32
	VirtualSystemDescriptionType_ParallelPortHost VirtualSystemDescriptionType = 33
	VirtualSystemDescriptionType_CloudInstanceShape VirtualSystemDescriptionType = 34
	VirtualSystemDescriptionType_CloudDomain    VirtualSystemDescriptionType = 35
	VirtualSystemDescriptionType_CloudBucket    VirtualSystemDescriptionType = 36
	VirtualSystemDescriptionType_CloudOCIVCN    VirtualSystemDescriptionType = 37
	VirtualSystemDescriptionType_CloudPublicIP  VirtualSystemDescriptionType = 38
	VirtualSystemDescriptionType_CloudOCIVCNID  VirtualSystemDescriptionType = 39
	VirtualSystemDescriptionType_CloudOCIVCNCompartment VirtualSystemDescriptionType = 40
	VirtualSystemDescriptionType_CloudOCIVCNSubnet VirtualSystemDescriptionType = 41
	VirtualSystemDescriptionType_CloudOCIVCNIP  VirtualSystemDescriptionType = 42
	VirtualSystemDescriptionType_CloudKeepObject VirtualSystemDescriptionType = 43
	VirtualSystemDescriptionType_CloudLaunchInstance VirtualSystemDescriptionType = 44
	VirtualSystemDescriptionType_CloudImageName VirtualSystemDescriptionType = 45
	VirtualSystemDescriptionType_TPM            VirtualSystemDescriptionType = 46
	VirtualSystemDescriptionType_BIOS           VirtualSystemDescriptionType = 47
	VirtualSystemDescriptionType_PCIExpressDevice VirtualSystemDescriptionType = 48
	VirtualSystemDescriptionType_Unattended     VirtualSystemDescriptionType = 49
	VirtualSystemDescriptionType_UnattendedInstallIso VirtualSystemDescriptionType = 50
	VirtualSystemDescriptionType_UnattendedAuxiliaryIso VirtualSystemDescriptionType = 51
	VirtualSystemDescriptionType_UnattendedHostname VirtualSystemDescriptionType = 52
	VirtualSystemDescriptionType_UnattendedUsername VirtualSystemDescriptionType = 53
	VirtualSystemDescriptionType_UnattendedPassword VirtualSystemDescriptionType = 54
	VirtualSystemDescriptionType_UnattendedProductKey VirtualSystemDescriptionType = 55
	VirtualSystemDescriptionType_UnattendedFullName VirtualSystemDescriptionType = 56
	VirtualSystemDescriptionType_UnattendedEmail  VirtualSystemDescriptionType = 57
	VirtualSystemDescriptionType_UnattendedLicenseFile VirtualSystemDescriptionType = 58
	VirtualSystemDescriptionType_UnattendedLocale VirtualSystemDescriptionType = 59
	VirtualSystemDescriptionType_UnattendedCountry VirtualSystemDescriptionType = 60
	VirtualSystemDescriptionType_UnattendedTimeZone VirtualSystemDescriptionType = 61
	VirtualSystemDescriptionType_UnattendedAdditionsIso VirtualSystemDescriptionType = 62
	VirtualSystemDescriptionType_UnattendedValidationLevel VirtualSystemDescriptionType = 63
	VirtualSystemDescriptionType_UnattendedImageIndex VirtualSystemDescriptionType = 64
	VirtualSystemDescriptionType_UnattendedScript VirtualSystemDescriptionType = 65
)

// VirtualSystemDescriptionValueType 虚拟系统描述值类型枚举
type VirtualSystemDescriptionValueType int32

const (
	VirtualSystemDescriptionValueType_Original  VirtualSystemDescriptionValueType = 0
	VirtualSystemDescriptionValueType_Config    VirtualSystemDescriptionValueType = 1
	VirtualSystemDescriptionValueType_Extra     VirtualSystemDescriptionValueType = 2
)

// VFSType 文件系统类型枚举
type VFSType int32

const (
	VFSType_File      VFSType = 0
	VFSType_HTTP      VFSType = 1
	VFSType_HTTPS     VFSType = 2
	VFSType_FTP       VFSType = 3
	VFSType_FTPS      VFSType = 4
	VFSType_S3        VFSType = 5
	VFSType_WebDAV    VFSType = 6
	VFSType_SFTP      VFSType = 7
	VFSType_SMB       VFSType = 8
	VFSType_SMB2      VFSType = 9
)

// VFSFileMode 文件模式枚举
type VFSFileMode int32

const (
	VFSFileMode_Read   VFSFileMode = 0
	VFSFileMode_Create VFSFileMode = 1
	VFSFileMode_Overwrite VFSFileMode = 2
)

// MouseButtonState 鼠标按钮状态枚举
type MouseButtonState int32

const (
	MouseButtonState_LeftButton   MouseButtonState = 0x01
	MouseButtonState_RightButton  MouseButtonState = 0x02
	MouseButtonState_MouseWheelUp MouseButtonState = 0x08
	MouseButtonState_MouseWheelDown MouseButtonState = 0x10
)

// TouchContactState 触摸接触状态枚举
type TouchContactState int32

const (
	TouchContactState_None     TouchContactState = 0
	TouchContactState_InContact TouchContactState = 1
	TouchContactState_InRange  TouchContactState = 2
)

// FramebufferCapabilities 帧缓冲能力枚举
type FramebufferCapabilities int32

const (
	FramebufferCapabilities_UpdateImage      FramebufferCapabilities = 0x01
	FramebufferCapabilities_VHWA             FramebufferCapabilities = 0x02
	FramebufferCapabilities_RenderCursor     FramebufferCapabilities = 0x04
	FramebufferCapabilities_MoveCursor       FramebufferCapabilities = 0x08
	FramebufferCapabilities_HideCursor       FramebufferCapabilities = 0x10
	FramebufferCapabilities_UseBitmap        FramebufferCapabilities = 0x20
)

// ScreenLayoutMode 屏幕布局模式枚举
type ScreenLayoutMode int32

const (
	ScreenLayoutMode_Apply   ScreenLayoutMode = 0
	ScreenLayoutMode_Reset   ScreenLayoutMode = 1
)

// MonitorStatus 显示器状态枚举
type MonitorStatus int32

const (
	MonitorStatus_Disabled  MonitorStatus = 0
	MonitorStatus_Enabled   MonitorStatus = 1
	MonitorStatus_Blank     MonitorStatus = 2
)

// GuestMonitorStatus 客户机显示器状态枚举
type GuestMonitorStatus = MonitorStatus

// GuestMonitorChangedEventType 客户机显示器变更事件类型枚举
type GuestMonitorChangedEventType int32

const (
	GuestMonitorChangedEventType_Enabled  GuestMonitorChangedEventType = 0
	GuestMonitorChangedEventType_Disabled GuestMonitorChangedEventType = 1
	GuestMonitorChangedEventType_NewOrigin GuestMonitorChangedEventType = 2
)

// VRDEAuthType VRDE 认证类型枚举
type VRDEAuthType int32

const (
	VRDEAuthType_Null   VRDEAuthType = 0
	VRDEAuthType_External VRDEAuthType = 1
	VRDEAuthType_Guest  VRDEAuthType = 2
	VRDEAuthType_Null_2 VRDEAuthType = 3
)

// VRDEAuthResult VRDE 认证结果枚举
type VRDEAuthResult int32

const (
	VRDEAuthResult_Accepted    VRDEAuthResult = 0
	VRDEAuthResult_Rejected    VRDEAuthResult = 1
	VRDEAuthResult_Denied      VRDEAuthResult = 2
)

// VRDEProperty VRDE 属性枚举
type VRDEProperty string

const (
	VRDEProperty_TCP_Ports     VRDEProperty = "TCP/Ports"
	VRDEProperty_TCP_Address   VRDEProperty = "TCP/Address"
	VRDEProperty_AuthType      VRDEProperty = "AuthType"
	VRDEProperty_AuthTimeout   VRDEProperty = "AuthTimeout"
	VRDEProperty_AuthLibrary   VRDEProperty = "AuthLibrary"
	VRDEProperty_LogEnabled    VRDEProperty = "LogEnabled"
	VRDEProperty_LogLevel      VRDEProperty = "LogLevel"
	VRDEProperty_VideoChannel  VRDEProperty = "VideoChannel"
	VRDEProperty_VideoChannelQuality VRDEProperty = "VideoChannel/Quality"
	VRDEProperty_VideoChannel_FPS VRDEProperty = "VideoChannel/FPS"
	VRDEProperty_VideoChannel_MaxSize VRDEProperty = "VideoChannel/MaxSize"
	VRDEProperty_VideoChannel_Options VRDEProperty = "VideoChannel/Options"
	VRDEProperty_ClientDragAndDrop VRDEProperty = "Client/DragAndDrop"
	VRDEProperty_ClientFileTransfer VRDEProperty = "Client/FileTransfer"
)

// HWVirtExProperty 硬件虚拟化属性枚举
type HWVirtExProperty string

const (
	HWVirtExProperty_Enabled      HWVirtExProperty = "HWVirtEx/Enabled"
	HWVirtExProperty_NestedPaging HWVirtExProperty = "HWVirtEx/NestedPaging"
	HWVirtExProperty_LargePages   HWVirtExProperty = "HWVirtEx/LargePages"
	HWVirtExProperty_Force        HWVirtExProperty = "HWVirtEx/Force"
)

// VMExecutionEngine 虚拟机执行引擎枚举
type VMExecutionEngine int32

const (
	VMExecutionEngine_Default   VMExecutionEngine = 0
	VMExecutionEngine_Rec       VMExecutionEngine = 1
	VMExecutionEngine_Interpreter VMExecutionEngine = 2
	VMExecutionEngine_Hybrid    VMExecutionEngine = 3
)

// VMProcPriority 虚拟机进程优先级枚举
type VMProcPriority int32

const (
	VMProcPriority_Default   VMProcPriority = 0
	VMProcPriority_Flat      VMProcPriority = 1
	VMProcPriority_Low       VMProcPriority = 2
	VMProcPriority_Normal    VMProcPriority = 3
	VMProcPriority_High      VMProcPriority = 4
)

// VMThreadPriority 虚拟机线程优先级枚举
type VMThreadPriority int32

const (
	VMThreadPriority_Default VMThreadPriority = 0
	VMThreadPriority_Low     VMThreadPriority = 1
	VMThreadPriority_Normal  VMThreadPriority = 2
	VMThreadPriority_High    VMThreadPriority = 3
)

// VMThreadExecutionCap 虚拟机线程执行上限枚举
type VMThreadExecutionCap int32

const (
	VMThreadExecutionCap_Default VMThreadExecutionCap = 0
	VMThreadExecutionCap_10      VMThreadExecutionCap = 10
	VMThreadExecutionCap_20      VMThreadExecutionCap = 20
	VMThreadExecutionCap_30      VMThreadExecutionCap = 30
	VMThreadExecutionCap_40      VMThreadExecutionCap = 40
	VMThreadExecutionCap_50      VMThreadExecutionCap = 50
	VMThreadExecutionCap_60      VMThreadExecutionCap = 60
	VMThreadExecutionCap_70      VMThreadExecutionCap = 70
	VMThreadExecutionCap_80      VMThreadExecutionCap = 80
	VMThreadExecutionCap_90      VMThreadExecutionCap = 90
	VMThreadExecutionCap_100     VMThreadExecutionCap = 100
)

// VMHaltOnKernelPanic 虚拟机内核恐慌时暂停枚举
type VMHaltOnKernelPanic int32

const (
	VMHaltOnKernelPanic_Off  VMHaltOnKernelPanic = 0
	VMHaltOnKernelPanic_On   VMHaltOnKernelPanic = 1
)

// VMFault 虚拟机故障枚举
type VMFault int32

const (
	VMFault_None              VMFault = 0
	VMFault_Generic           VMFault = 1
	VMFault_InvalidVMHandle   VMFault = 2
	VMFault_ObjectBusy        VMFault = 3
	VMFault_IoError           VMFault = 4
	VMFault_PDMDeviceConflict VMFault = 5
	VMFault_HostError         VMFault = 6
	VMFault_IPE               VMFault = 7
)

// IOMMUType IOMMU 类型枚举
type IOMMUType int32

const (
	IOMMUType_None   IOMMUType = 0
	IOMMUType_Auto   IOMMUType = 1
	IOMMUType_AMD    IOMMUType = 2
	IOMMUType_Intel  IOMMUType = 3
	IOMMUType_ARM    IOMMUType = 4
)

// TPMType TPM 类型枚举
type TPMType int32

const (
	TPMType_None  TPMType = 0
	TPMType_v1_2  TPMType = 1
	TPMType_v2_0  TPMType = 2
	TPMType_Swtpm TPMType = 3
)

// TPMConnectionType TPM 连接类型枚举
type TPMConnectionType int32

const (
	TPMConnectionType_LPC   TPMConnectionType = 0
	TPMConnectionType_TIS   TPMConnectionType = 1
	TPMConnectionType_CRB   TPMConnectionType = 2
)

// UefiVariableType UEFI 变量类型枚举
type UefiVariableType int32

const (
	UefiVariableType_NonVolatile  UefiVariableType = 0
	UefiVariableType_Boot         UefiVariableType = 1
	UefiVariableType_Runtime      UefiVariableType = 2
	UefiVariableType_HardwareErrorRecord UefiVariableType = 3
	UefiVariableType_Authenticated UefiVariableType = 4
	UefiVariableType_TimeBasedAuthenticated UefiVariableType = 5
)

// UefiVariableAttributes UEFI 变量属性枚举
type UefiVariableAttributes int32

const (
	UefiVariableAttributes_NonVolatile           UefiVariableAttributes = 0x00000001
	UefiVariableAttributes_BootServiceAccess     UefiVariableAttributes = 0x00000002
	UefiVariableAttributes_RuntimeServiceAccess  UefiVariableAttributes = 0x00000004
	UefiVariableAttributes_HardwareErrorRecord   UefiVariableAttributes = 0x00000008
	UefiVariableAttributes_AuthenticatedWriteAccess UefiVariableAttributes = 0x00000100
	UefiVariableAttributes_TimeBasedAuthenticatedWriteAccess UefiVariableAttributes = 0x00000200
	UefiVariableAttributes_PrepareForAccess      UefiVariableAttributes = 0x00000400
)

// SettingsVersion 设置版本枚举
type SettingsVersion int32

const (
	SettingsVersion_Null                SettingsVersion = 0
	SettingsVersion_v1_0                SettingsVersion = 1
	SettingsVersion_v1_1                SettingsVersion = 2
	SettingsVersion_v1_2                SettingsVersion = 3
	SettingsVersion_v1_3pre             SettingsVersion = 4
	SettingsVersion_v1_3                SettingsVersion = 5
	SettingsVersion_v1_4                SettingsVersion = 6
	SettingsVersion_v1_5                SettingsVersion = 7
	SettingsVersion_v1_6                SettingsVersion = 8
	SettingsVersion_v1_7                SettingsVersion = 9
	SettingsVersion_v1_8                SettingsVersion = 10
	SettingsVersion_v1_9                SettingsVersion = 11
	SettingsVersion_v1_10               SettingsVersion = 12
	SettingsVersion_v1_11               SettingsVersion = 13
	SettingsVersion_v1_12               SettingsVersion = 14
	SettingsVersion_v1_13               SettingsVersion = 15
	SettingsVersion_v1_14               SettingsVersion = 16
	SettingsVersion_v1_15               SettingsVersion = 17
	SettingsVersion_v1_16               SettingsVersion = 18
	SettingsVersion_v1_17               SettingsVersion = 19
	SettingsVersion_v1_18               SettingsVersion = 20
	SettingsVersion_v1_19               SettingsVersion = 21
	SettingsVersion_Future              SettingsVersion = 9999999
)