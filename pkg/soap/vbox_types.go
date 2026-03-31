package soap

import "encoding/xml"

// VirtualBox SOAP 命名空间
const (
	NamespaceSOAP      = "http://schemas.xmlsoap.org/soap/envelope/"
	NamespaceVBox      = "http://www.virtualbox.org/"
	NamespaceVBoxSOAP  = "http://www.virtualbox.org/soap/1.2"
)

// ManagedObjectRef 托管对象引用
type ManagedObjectRef struct {
	XMLName xml.Name `xml:"urn:vim25:managedObjectRef"`
	Type    string   `xml:"type,attr"`
	Value   string   `xml:",chardata"`
}

// IVirtualBoxRef VirtualBox 主对象引用
type IVirtualBoxRef struct {
	XMLName xml.Name `xml:"_this"`
	Value   ManagedObjectRef
}

// IMachineRef 虚拟机对象引用
type IMachineRef struct {
	XMLName xml.Name `xml:"_this"`
	Value   ManagedObjectRef
}

// ISessionRef 会话对象引用
type ISessionRef struct {
	XMLName xml.Name `xml:"_this"`
	Value   ManagedObjectRef
}

// IConsoleRef 控制台对象引用
type IConsoleRef struct {
	XMLName xml.Name `xml:"_this"`
	Value   ManagedObjectRef
}

// IDisplayRef 显示对象引用
type IDisplayRef struct {
	XMLName xml.Name `xml:"_this"`
	Value   ManagedObjectRef
}

// IMediumRef 存储介质对象引用
type IMediumRef struct {
	XMLName xml.Name `xml:"_this"`
	Value   ManagedObjectRef
}

// ISnapshotRef 快照对象引用
type ISnapshotRef struct {
	XMLName xml.Name `xml:"_this"`
	Value   ManagedObjectRef
}

// IProgressRef 进度对象引用
type IProgressRef struct {
	XMLName xml.Name `xml:"_this"`
	Value   ManagedObjectRef
}

// IUSBDeviceFilterRef USB 设备过滤器引用
type IUSBDeviceFilterRef struct {
	XMLName xml.Name `xml:"_this"`
	Value   ManagedObjectRef
}

// IHostRef 主机对象引用
type IHostRef struct {
	XMLName xml.Name `xml:"_this"`
	Value   ManagedObjectRef
}

// INetworkAdapterRef 网络适配器引用
type INetworkAdapterRef struct {
	XMLName xml.Name `xml:"_this"`
	Value   ManagedObjectRef
}

// IStorageControllerRef 存储控制器引用
type IStorageControllerRef struct {
	XMLName xml.Name `xml:"_this"`
	Value   ManagedObjectRef
}

// IGuestRef 客户机引用
type IGuestRef struct {
	XMLName xml.Name `xml:"_this"`
	Value   ManagedObjectRef
}

// ISystemPropertiesRef 系统属性引用
type ISystemPropertiesRef struct {
	XMLName xml.Name `xml:"_this"`
	Value   ManagedObjectRef
}

// 响应类型

// GetMachinesResponse 获取虚拟机列表响应
type GetMachinesResponse struct {
	XMLName xml.Name         `xml:"GetMachinesResponse"`
	Return  []ManagedObjectRef `xml:"return"`
}

// GetMachineResponse 获取虚拟机响应
type GetMachineResponse struct {
	XMLName xml.Name       `xml:"GetMachineResponse"`
	Return  ManagedObjectRef `xml:"return"`
}

// GetVersionResponse 获取版本响应
type GetVersionResponse struct {
	XMLName xml.Name `xml:"GetVersionResponse"`
	Return  string   `xml:"return"`
}

// GetVersionRevResponse 获取版本修订号响应
type GetVersionRevResponse struct {
	XMLName xml.Name `xml:"GetVersionRevResponse"`
	Return  uint64   `xml:"return"`
}

// GetAPIVersionResponse 获取 API 版本响应
type GetAPIVersionResponse struct {
	XMLName xml.Name `xml:"GetAPIVersionResponse"`
	Return  string   `xml:"return"`
}

// GetHostResponse 获取主机响应
type GetHostResponse struct {
	XMLName xml.Name       `xml:"GetHostResponse"`
	Return  ManagedObjectRef `xml:"return"`
}

// GetSystemPropertiesResponse 获取系统属性响应
type GetSystemPropertiesResponse struct {
	XMLName xml.Name       `xml:"GetSystemPropertiesResponse"`
	Return  ManagedObjectRef `xml:"return"`
}

// CreateMachineResponse 创建虚拟机响应
type CreateMachineResponse struct {
	XMLName xml.Name       `xml:"CreateMachineResponse"`
	Return  ManagedObjectRef `xml:"return"`
}

// OpenMachineResponse 打开虚拟机响应
type OpenMachineResponse struct {
	XMLName xml.Name       `xml:"OpenMachineResponse"`
	Return  ManagedObjectRef `xml:"return"`
}

// RegisterMachineResponse 注册虚拟机响应
type RegisterMachineResponse struct {
	XMLName xml.Name `xml:"RegisterMachineResponse"`
}

// GetOSTypeResponse 获取操作系统类型响应
type GetOSTypeResponse struct {
	XMLName xml.Name       `xml:"GetOSTypeResponse"`
	Return  ManagedObjectRef `xml:"return"`
}

// GetOSTypesResponse 获取所有操作系统类型响应
type GetOSTypesResponse struct {
	XMLName xml.Name         `xml:"GetOSTypesResponse"`
	Return  []ManagedObjectRef `xml:"return"`
}

// GetHardDisksResponse 获取硬盘列表响应
type GetHardDisksResponse struct {
	XMLName xml.Name         `xml:"GetHardDisksResponse"`
	Return  []ManagedObjectRef `xml:"return"`
}

// GetDVDImagesResponse 获取 DVD 镜像列表响应
type GetDVDImagesResponse struct {
	XMLName xml.Name         `xml:"GetDVDImagesResponse"`
	Return  []ManagedObjectRef `xml:"return"`
}

// GetFloppyImagesResponse 获取软盘镜像列表响应
type GetFloppyImagesResponse struct {
	XMLName xml.Name         `xml:"GetFloppyImagesResponse"`
	Return  []ManagedObjectRef `xml:"return"`
}

// CreateSessionResponse 创建会话响应
type CreateSessionResponse struct {
	XMLName xml.Name       `xml:"CreateSessionResponse"`
	Return  ManagedObjectRef `xml:"return"`
}

// GetSessionResponse 获取会话响应
type GetSessionResponse struct {
	XMLName xml.Name       `xml:"GetSessionResponse"`
	Return  ManagedObjectRef `xml:"return"`
}

// GetConsoleResponse 获取控制台响应
type GetConsoleResponse struct {
	XMLName xml.Name       `xml:"GetConsoleResponse"`
	Return  ManagedObjectRef `xml:"return"`
}

// GetDisplayResponse 获取显示响应
type GetDisplayResponse struct {
	XMLName xml.Name       `xml:"GetDisplayResponse"`
	Return  ManagedObjectRef `xml:"return"`
}

// GetSnapshotResponse 获取快照响应
type GetSnapshotResponse struct {
	XMLName xml.Name       `xml:"GetSnapshotResponse"`
	Return  ManagedObjectRef `xml:"return"`
}

// GetSnapshotsResponse 获取快照列表响应
type GetSnapshotsResponse struct {
	XMLName xml.Name         `xml:"GetSnapshotsResponse"`
	Return  []ManagedObjectRef `xml:"return"`
}

// GetProgressResponse 获取进度响应
type GetProgressResponse struct {
	XMLName xml.Name       `xml:"GetProgressResponse"`
	Return  ManagedObjectRef `xml:"return"`
}

// FindMediumResponse 查找存储介质响应
type FindMediumResponse struct {
	XMLName xml.Name       `xml:"FindMediumResponse"`
	Return  ManagedObjectRef `xml:"return"`
}

// CreateHardDiskResponse 创建硬盘响应
type CreateHardDiskResponse struct {
	XMLName xml.Name       `xml:"CreateHardDiskResponse"`
	Return  ManagedObjectRef `xml:"return"`
}

// CreateDVDImageResponse 创建 DVD 镜像响应
type CreateDVDImageResponse struct {
	XMLName xml.Name       `xml:"CreateDVDImageResponse"`
	Return  ManagedObjectRef `xml:"return"`
}

// CreateFloppyImageResponse 创建软盘镜像响应
type CreateFloppyImageResponse struct {
	XMLName xml.Name       `xml:"CreateFloppyImageResponse"`
	Return  ManagedObjectRef `xml:"return"`
}

// CloseMediumResponse 关闭存储介质响应
type CloseMediumResponse struct {
	XMLName xml.Name `xml:"CloseMediumResponse"`
}

// 虚拟机属性响应

// GetNameResponse 获取名称响应
type GetNameResponse struct {
	XMLName xml.Name `xml:"GetNameResponse"`
	Return  string   `xml:"return"`
}

// GetStateResponse 获取状态响应
type GetStateResponse struct {
	XMLName xml.Name `xml:"GetStateResponse"`
	Return  int32    `xml:"return"` // MachineState 枚举
}

// GetOSTypeIdResponse 获取操作系统类型 ID 响应
type GetOSTypeIdResponse struct {
	XMLName xml.Name `xml:"GetOSTypeIdResponse"`
	Return  string   `xml:"return"`
}

// GetMemorySizeResponse 获取内存大小响应
type GetMemorySizeResponse struct {
	XMLName xml.Name `xml:"GetMemorySizeResponse"`
	Return  uint32   `xml:"return"` // MB
}

// GetVRAMSizeResponse 获取显存大小响应
type GetVRAMSizeResponse struct {
	XMLName xml.Name `xml:"GetVRAMSizeResponse"`
	Return  uint32   `xml:"return"` // MB
}

// GetCPUCountResponse 获取 CPU 数量响应
type GetCPUCountResponse struct {
	XMLName xml.Name `xml:"GetCPUCountResponse"`
	Return  uint32   `xml:"return"`
}

// GetCPUExecutionCapResponse 获取 CPU 执行上限响应
type GetCPUExecutionCapResponse struct {
	XMLName xml.Name `xml:"GetCPUExecutionCapResponse"`
	Return  uint32   `xml:"return"`
}

// GetDescriptionResponse 获取描述响应
type GetDescriptionResponse struct {
	XMLName xml.Name `xml:"GetDescriptionResponse"`
	Return  string   `xml:"return"`
}

// GetGroupsResponse 获取分组列表响应
type GetGroupsResponse struct {
	XMLName xml.Name `xml:"GetGroupsResponse"`
	Return  []string `xml:"return"`
}

// GetNetworkAdapterResponse 获取网络适配器响应
type GetNetworkAdapterResponse struct {
	XMLName xml.Name       `xml:"GetNetworkAdapterResponse"`
	Return  ManagedObjectRef `xml:"return"`
}

// GetStorageControllerByNameResponse 按名称获取存储控制器响应
type GetStorageControllerByNameResponse struct {
	XMLName xml.Name       `xml:"GetStorageControllerByNameResponse"`
	Return  ManagedObjectRef `xml:"return"`
}

// GetStorageControllersResponse 获取存储控制器列表响应
type GetStorageControllersResponse struct {
	XMLName xml.Name         `xml:"GetStorageControllersResponse"`
	Return  []ManagedObjectRef `xml:"return"`
}

// GetUSBControllersResponse 获取 USB 控制器列表响应
type GetUSBControllersResponse struct {
	XMLName xml.Name         `xml:"GetUSBControllersResponse"`
	Return  []ManagedObjectRef `xml:"return"`
}

// GetGuestAdditionsVersionResponse 获取客户机增强版本响应
type GetGuestAdditionsVersionResponse struct {
	XMLName xml.Name `xml:"GetGuestAdditionsVersionResponse"`
	Return  string   `xml:"return"`
}

// 进度属性响应

// GetPercentCompleteResponse 获取完成百分比响应
type GetPercentCompleteResponse struct {
	XMLName xml.Name `xml:"GetPercentCompleteResponse"`
	Return  uint32   `xml:"return"` // 0-100
}

// GetCompletedResponse 获取完成状态响应
type GetCompletedResponse struct {
	XMLName xml.Name `xml:"GetCompletedResponse"`
	Return  bool     `xml:"return"`
}

// GetResultCodeResponse 获取结果码响应
type GetResultCodeResponse struct {
	XMLName xml.Name `xml:"GetResultCodeResponse"`
	Return  int32    `xml:"return"`
}

// GetErrorInfoResponse 获取错误信息响应
type GetErrorInfoResponse struct {
	XMLName xml.Name       `xml:"GetErrorInfoResponse"`
	Return  ManagedObjectRef `xml:"return"`
}

// 主机属性响应

// GetHostGetMemorySizeResponse 获取主机内存大小响应
type GetOperatingSystemResponse struct {
	XMLName xml.Name `xml:"GetOperatingSystemResponse"`
	Return  string   `xml:"return"`
}

// GetOSVersionResponse 获取操作系统版本响应
type GetOSVersionResponse struct {
	XMLName xml.Name `xml:"GetOSVersionResponse"`
	Return  string   `xml:"return"`
}

// GetArchitectureResponse 获取架构响应
type GetArchitectureResponse struct {
	XMLName xml.Name `xml:"GetArchitectureResponse"`
	Return  string   `xml:"return"`
}

// 操作系统类型属性响应

// GetOSTypeIdResponse 获取操作系统类型 ID 响应
type GetOSTypeIDResponse struct {
	XMLName xml.Name `xml:"GetIdResponse"`
	Return  string   `xml:"return"`
}

// GetOSTypeDescriptionResponse 获取操作系统类型描述响应
type GetOSTypeDescriptionResponse struct {
	XMLName xml.Name `xml:"GetDescriptionResponse"`
	Return  string   `xml:"return"`
}

// GetOSTypeFamilyIdResponse 获取操作系统类型家族 ID 响应
type GetOSTypeFamilyIdResponse struct {
	XMLName xml.Name `xml:"GetFamilyIdResponse"`
	Return  string   `xml:"return"`
}

// GetOSTypeFamilyDescriptionResponse 获取操作系统类型家族描述响应
type GetOSTypeFamilyDescriptionResponse struct {
	XMLName xml.Name `xml:"GetFamilyDescriptionResponse"`
	Return  string   `xml:"return"`
}

// GetOSTypeIs64BitResponse 获取是否 64 位响应
type GetOSTypeIs64BitResponse struct {
	XMLName xml.Name `xml:"GetIs64BitResponse"`
	Return  bool     `xml:"return"`
}

// GetOSTypeRecommendedRAMResponse 获取推荐内存响应
type GetOSTypeRecommendedRAMResponse struct {
	XMLName xml.Name `xml:"GetRecommendedRAMResponse"`
	Return  uint32   `xml:"return"` // MB
}

// GetOSTypeRecommendedVRAMResponse 获取推荐显存响应
type GetOSTypeRecommendedVRAMResponse struct {
	XMLName xml.Name `xml:"GetRecommendedVRAMResponse"`
	Return  uint32   `xml:"return"` // MB
}

// GetOSTypeRecommendedHDDResponse 获取推荐硬盘响应
type GetOSTypeRecommendedHDDResponse struct {
	XMLName xml.Name `xml:"GetRecommendedHDDResponse"`
	Return  uint64   `xml:"return"` // bytes
}

// 存储介质属性响应

// GetMediumIdResponse 获取存储介质 ID 响应
type GetMediumIdResponse struct {
	XMLName xml.Name `xml:"GetIdResponse"`
	Return  string   `xml:"return"`
}

// GetMediumLocationResponse 获取存储介质位置响应
type GetMediumLocationResponse struct {
	XMLName xml.Name `xml:"GetLocationResponse"`
	Return  string   `xml:"return"`
}

// GetMediumFormatResponse 获取存储介质格式响应
type GetMediumFormatResponse struct {
	XMLName xml.Name `xml:"GetFormatResponse"`
	Return  string   `xml:"return"`
}

// GetMediumSizeResponse 获取存储介质大小响应
type GetMediumSizeResponse struct {
	XMLName xml.Name `xml:"GetSizeResponse"`
	Return  uint64   `xml:"return"` // bytes
}

// GetMediumActualSizeResponse 获取存储介质实际大小响应
type GetMediumActualSizeResponse struct {
	XMLName xml.Name `xml:"GetActualSizeResponse"`
	Return  uint64   `xml:"return"` // bytes
}

// GetMediumTypeResponse 获取存储介质类型响应
type GetMediumTypeResponse struct {
	XMLName xml.Name `xml:"GetTypeResponse"`
	Return  string   `xml:"return"` // Normal, Immutable, Writethrough
}

// GetMediumParentResponse 获取存储介质父节点响应
type GetMediumParentResponse struct {
	XMLName xml.Name       `xml:"GetParentResponse"`
	Return  ManagedObjectRef `xml:"return"`
}

// GetMediumChildrenResponse 获取存储介质子节点响应
type GetMediumChildrenResponse struct {
	XMLName xml.Name         `xml:"GetChildrenResponse"`
	Return  []ManagedObjectRef `xml:"return"`
}

// 快照属性响应

// GetSnapshotIdResponse 获取快照 ID 响应
type GetSnapshotIdResponse struct {
	XMLName xml.Name `xml:"GetIdResponse"`
	Return  string   `xml:"return"`
}

// GetSnapshotNameResponse 获取快照名称响应
type GetSnapshotNameResponse struct {
	XMLName xml.Name `xml:"GetNameResponse"`
	Return  string   `xml:"return"`
}

// GetSnapshotDescriptionResponse 获取快照描述响应
type GetSnapshotDescriptionResponse struct {
	XMLName xml.Name `xml:"GetDescriptionResponse"`
	Return  string   `xml:"return"`
}

// GetSnapshotTimeStampResponse 获取快照时间戳响应
type GetSnapshotTimeStampResponse struct {
	XMLName xml.Name `xml:"GetTimeStampResponse"`
	Return  int64    `xml:"return"` // microseconds since epoch
}

// GetSnapshotChildrenResponse 获取快照子节点响应
type GetSnapshotChildrenResponse struct {
	XMLName xml.Name         `xml:"GetChildrenResponse"`
	Return  []ManagedObjectRef `xml:"return"`
}

// 网络适配器属性响应

// GetNetworkAdapterSlotResponse 获取网络适配器插槽响应
type GetNetworkAdapterSlotResponse struct {
	XMLName xml.Name `xml:"GetSlotResponse"`
	Return  uint32   `xml:"return"`
}

// GetNetworkAdapterEnabledResponse 获取网络适配器启用状态响应
type GetNetworkAdapterEnabledResponse struct {
	XMLName xml.Name `xml:"GetEnabledResponse"`
	Return  bool     `xml:"return"`
}

// GetNetworkAdapterTypeResponse 获取网络适配器类型响应
type GetNetworkAdapterTypeResponse struct {
	XMLName xml.Name `xml:"GetTypeResponse"`
	Return  string   `xml:"return"`
}

// GetNetworkAdapterAttachmentTypeResponse 获取网络适配器连接类型响应
type GetNetworkAdapterAttachmentTypeResponse struct {
	XMLName xml.Name `xml:"GetAttachmentTypeResponse"`
	Return  int32    `xml:"return"` // NetworkAttachmentType 枚举
}

// GetNetworkAdapterBridgedInterfaceResponse 获取网络适配器桥接接口响应
type GetNetworkAdapterBridgedInterfaceResponse struct {
	XMLName xml.Name `xml:"GetBridgedInterfaceResponse"`
	Return  string   `xml:"return"`
}

// GetNetworkAdapterInternalNetworkResponse 获取网络适配器内部网络响应
type GetNetworkAdapterInternalNetworkResponse struct {
	XMLName xml.Name `xml:"GetInternalNetworkResponse"`
	Return  string   `xml:"return"`
}

// GetNetworkAdapterMACAddressResponse 获取网络适配器 MAC 地址响应
type GetNetworkAdapterMACAddressResponse struct {
	XMLName xml.Name `xml:"GetMACAddressResponse"`
	Return  string   `xml:"return"`
}

// GetNetworkAdapterCableConnectedResponse 获取网络适配器网线连接状态响应
type GetNetworkAdapterCableConnectedResponse struct {
	XMLName xml.Name `xml:"GetCableConnectedResponse"`
	Return  bool     `xml:"return"`
}

// 存储控制器属性响应

// GetStorageControllerNameResponse 获取存储控制器名称响应
type GetStorageControllerNameResponse struct {
	XMLName xml.Name `xml:"GetNameResponse"`
	Return  string   `xml:"return"`
}

// GetStorageControllerMaxPortCountResponse 获取存储控制器最大端口数响应
type GetStorageControllerMaxPortCountResponse struct {
	XMLName xml.Name `xml:"GetMaxPortCountResponse"`
	Return  int32    `xml:"return"`
}

// GetStorageControllerPortCountResponse 获取存储控制器端口数响应
type GetStorageControllerPortCountResponse struct {
	XMLName xml.Name `xml:"GetPortCountResponse"`
	Return  int32    `xml:"return"`
}

// GetStorageControllerBusResponse 获取存储控制器总线类型响应
type GetStorageControllerBusResponse struct {
	XMLName xml.Name `xml:"GetBusResponse"`
	Return  int32    `xml:"return"` // StorageBus 枚举
}

// GetStorageControllerControllerTypeResponse 获取存储控制器控制器类型响应
type GetStorageControllerControllerTypeResponse struct {
	XMLName xml.Name `xml:"GetControllerTypeResponse"`
	Return  int32    `xml:"return"` // StorageControllerType 枚举
}

// GetStorageControllerMinPortCountResponse 获取存储控制器最小端口数响应
type GetStorageControllerMinPortCountResponse struct {
	XMLName xml.Name `xml:"GetMinPortCountResponse"`
	Return  int32    `xml:"return"`
}

// GetStorageControllerBootableResponse 获取存储控制器可启动响应
type GetStorageControllerBootableResponse struct {
	XMLName xml.Name `xml:"GetBootableResponse"`
	Return  bool     `xml:"return"`
}

// GetStorageControllerUseHostIOCacheResponse 获取存储控制器使用主机 IO 缓存响应
type GetStorageControllerUseHostIOCacheResponse struct {
	XMLName xml.Name `xml:"GetUseHostIOCacheResponse"`
	Return  bool     `xml:"return"`
}

// Session 相关类型
type GetSessionStateRequest struct {
	XMLName xml.Name
	This    ManagedObjectRef `xml:"_this"`
}

type GetSessionStateResponse struct {
	XMLName xml.Name `xml:"GetStateResponse"`
	Return  int32    `xml:"return"`
}

type GetSessionTypeRequest struct {
	XMLName xml.Name
	This    ManagedObjectRef `xml:"_this"`
}

// Session 相关类型定义
type GetSessionTypeResponse struct {
	XMLName xml.Name `xml:"GetTypeResponse"`
	Return  string   `xml:"return"`
}

type GetSessionNameRequest struct {
	XMLName xml.Name
	This    ManagedObjectRef `xml:"_this"`
}

type GetSessionNameResponse struct {
	XMLName xml.Name `xml:"GetNameResponse"`
	Return  string   `xml:"return"`
}

type SetSessionNameRequest struct {
	XMLName xml.Name
	This    ManagedObjectRef `xml:"_this"`
	Name    string           `xml:"name"`
}

type SetSessionNameResponse struct {
	XMLName xml.Name `xml:"SetNameResponse"`
}

type GetSessionMachineRequest struct {
	XMLName xml.Name
	This    ManagedObjectRef `xml:"_this"`
}

type GetSessionMachineResponse struct {
	XMLName xml.Name       `xml:"GetMachineResponse"`
	Return  ManagedObjectRef `xml:"return"`
}

type GetSessionConsoleRequest struct {
	XMLName xml.Name
	This    ManagedObjectRef `xml:"_this"`
}

type GetSessionConsoleResponse struct {
	XMLName xml.Name       `xml:"GetConsoleResponse"`
	Return  ManagedObjectRef `xml:"return"`
}

type UnlockMachineRequest struct {
	XMLName xml.Name
	This    ManagedObjectRef `xml:"_this"`
}

type UnlockMachineResponse struct {
	XMLName xml.Name `xml:"UnlockMachineResponse"`
}

type GetConsoleSessionRequest struct {
	XMLName xml.Name
	This    ManagedObjectRef `xml:"_this"`
}

type GetConsoleSessionResponse struct {
	XMLName xml.Name       `xml:"GetSessionResponse"`
	Return  ManagedObjectRef `xml:"return"`
}

type GetConsoleMachineRequest struct {
	XMLName xml.Name
	This    ManagedObjectRef `xml:"_this"`
}

type GetConsoleMachineResponse struct {
	XMLName xml.Name       `xml:"GetMachineResponse"`
	Return  ManagedObjectRef `xml:"return"`
}

type GetConsoleStateRequest struct {
	XMLName xml.Name
	This    ManagedObjectRef `xml:"_this"`
}

type GetConsoleStateResponse struct {
	XMLName xml.Name `xml:"GetStateResponse"`
	Return  int32    `xml:"return"`
}

type GetPowerUPCountRequest struct {
	XMLName xml.Name
	This    ManagedObjectRef `xml:"_this"`
}

type GetPowerUPCountResponse struct {
	XMLName xml.Name `xml:"GetPowerUPCountResponse"`
	Return  uint32   `xml:"return"`
}

type GetStartTimeRequest struct {
	XMLName xml.Name
	This    ManagedObjectRef `xml:"_this"`
}

type GetStartTimeResponse struct {
	XMLName xml.Name `xml:"GetStartTimeResponse"`
	Return  int64    `xml:"return"`
}

type GetDisplayRequest struct {
	XMLName xml.Name
	This    ManagedObjectRef `xml:"_this"`
}

type GetDisplayResponse struct {
	XMLName xml.Name       `xml:"GetDisplayResponse"`
	Return  ManagedObjectRef `xml:"return"`
}

type GetMouseRequest struct {
	XMLName xml.Name
	This    ManagedObjectRef `xml:"_this"`
}

type GetMouseResponse struct {
	XMLName xml.Name       `xml:"GetMouseResponse"`
	Return  ManagedObjectRef `xml:"return"`
}

type GetKeyboardRequest struct {
	XMLName xml.Name
	This    ManagedObjectRef `xml:"_this"`
}

type GetKeyboardResponse struct {
	XMLName xml.Name       `xml:"GetKeyboardResponse"`
	Return  ManagedObjectRef `xml:"return"`
}

type GetDebuggerRequest struct {
	XMLName xml.Name
	This    ManagedObjectRef `xml:"_this"`
}

type GetDebuggerResponse struct {
	XMLName xml.Name       `xml:"GetDebuggerResponse"`
	Return  ManagedObjectRef `xml:"return"`
}

type GetConsoleUSBDevicesRequest struct {
	XMLName xml.Name
	This    ManagedObjectRef `xml:"_this"`
}

type GetConsoleUSBDevicesResponse struct {
	XMLName xml.Name         `xml:"GetUSBDevicesResponse"`
	Return  []ManagedObjectRef `xml:"return"`
}

type GetAttachedUSBDevicesRequest struct {
	XMLName xml.Name
	This    ManagedObjectRef `xml:"_this"`
}

type GetAttachedUSBDevicesResponse struct {
	XMLName xml.Name         `xml:"GetAttachedUSBDevicesResponse"`
	Return  []ManagedObjectRef `xml:"return"`
}

type AttachUSBDeviceRequest struct {
	XMLName xml.Name
	This    ManagedObjectRef `xml:"_this"`
	Id      ManagedObjectRef `xml:"id"`
}

type AttachUSBDeviceResponse struct {
	XMLName xml.Name `xml:"AttachUSBDeviceResponse"`
}

type DetachUSBDeviceRequest struct {
	XMLName xml.Name
	This    ManagedObjectRef `xml:"_this"`
	Id      ManagedObjectRef `xml:"id"`
}

type DetachUSBDeviceResponse struct {
	XMLName xml.Name `xml:"DetachUSBDeviceResponse"`
}

type GetGuestRequest struct {
	XMLName xml.Name
	This    ManagedObjectRef `xml:"_this"`
}

type GetGuestResponse struct {
	XMLName xml.Name       `xml:"GetGuestResponse"`
	Return  ManagedObjectRef `xml:"return"`
}

type GetRemoteDisplayServerRequest struct {
	XMLName xml.Name
	This    ManagedObjectRef `xml:"_this"`
}

type GetRemoteDisplayServerResponse struct {
	XMLName xml.Name       `xml:"GetRemoteDisplayServerResponse"`
	Return  ManagedObjectRef `xml:"return"`
}
