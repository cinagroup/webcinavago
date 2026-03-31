package soap

import (
	"context"
	"encoding/xml"
	"fmt"
	"time"
)

// IVirtualBox IVirtualBox 接口封装
type IVirtualBox struct {
	client *Client
	ref    ManagedObjectRef
}

// NewIVirtualBox 创建 IVirtualBox 实例
func NewIVirtualBox(client *Client, ref ManagedObjectRef) *IVirtualBox {
	return &IVirtualBox{
		client: client,
		ref:    ref,
	}
}

// GetRef 获取对象引用
func (v *IVirtualBox) GetRef() ManagedObjectRef {
	return v.ref
}

// GetVersion 获取 VirtualBox 版本
func (v *IVirtualBox) GetVersion(ctx context.Context) (string, error) {
	req := &GetVersionRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "GetVersion"},
		This:    v.ref,
	}

	var resp GetVersionResponse
	if err := v.client.CallSOAP(ctx, "IVirtualBox_GetVersion", req, &resp); err != nil {
		return "", err
	}

	return resp.Return, nil
}

// GetVersionRev 获取版本修订号
func (v *IVirtualBox) GetVersionRev(ctx context.Context) (uint64, error) {
	req := &GetVersionRevRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "GetVersionRev"},
		This:    v.ref,
	}

	var resp GetVersionRevResponse
	if err := v.client.CallSOAP(ctx, "IVirtualBox_GetVersionRev", req, &resp); err != nil {
		return 0, err
	}

	return resp.Return, nil
}

// GetAPIVersion 获取 API 版本
func (v *IVirtualBox) GetAPIVersion(ctx context.Context) (string, error) {
	req := &GetAPIVersionRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "GetAPIVersion"},
		This:    v.ref,
	}

	var resp GetAPIVersionResponse
	if err := v.client.CallSOAP(ctx, "IVirtualBox_GetAPIVersion", req, &resp); err != nil {
		return "", err
	}

	return resp.Return, nil
}

// GetHost 获取主机对象
func (v *IVirtualBox) GetHost(ctx context.Context) (*IHost, error) {
	req := &GetHostRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "GetHost"},
		This:    v.ref,
	}

	var resp GetHostResponse
	if err := v.client.CallSOAP(ctx, "IVirtualBox_GetHost", req, &resp); err != nil {
		return nil, err
	}

	return NewIHost(v.client, resp.Return), nil
}

// GetSystemProperties 获取系统属性对象
func (v *IVirtualBox) GetSystemProperties(ctx context.Context) (*ISystemProperties, error) {
	req := &GetSystemPropertiesRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "GetSystemProperties"},
		This:    v.ref,
	}

	var resp GetSystemPropertiesResponse
	if err := v.client.CallSOAP(ctx, "IVirtualBox_GetSystemProperties", req, &resp); err != nil {
		return nil, err
	}

	return NewISystemProperties(v.client, resp.Return), nil
}

// GetMachines 获取所有虚拟机列表
func (v *IVirtualBox) GetMachines(ctx context.Context) ([]*IMachine, error) {
	req := &GetMachinesRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "GetMachines"},
		This:    v.ref,
	}

	var resp GetMachinesResponse
	if err := v.client.CallSOAP(ctx, "IVirtualBox_GetMachines", req, &resp); err != nil {
		return nil, err
	}

	machines := make([]*IMachine, 0, len(resp.Return))
	for _, ref := range resp.Return {
		machines = append(machines, NewIMachine(v.client, ref))
	}

	return machines, nil
}

// GetMachine 通过 ID 获取虚拟机
func (v *IVirtualBox) GetMachine(ctx context.Context, id string) (*IMachine, error) {
	req := &GetMachineRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "GetMachine"},
		This:    v.ref,
		Id:      id,
	}

	var resp GetMachineResponse
	if err := v.client.CallSOAP(ctx, "IVirtualBox_GetMachine", req, &resp); err != nil {
		return nil, err
	}

	return NewIMachine(v.client, resp.Return), nil
}

// FindMachine 通过名称查找虚拟机
func (v *IVirtualBox) FindMachine(ctx context.Context, name string) (*IMachine, error) {
	req := &FindMachineRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "FindMachine"},
		This:    v.ref,
		Name:    name,
	}

	var resp GetMachineResponse
	if err := v.client.CallSOAP(ctx, "IVirtualBox_FindMachine", req, &resp); err != nil {
		return nil, err
	}

	return NewIMachine(v.client, resp.Return), nil
}

// CreateMachine 创建虚拟机
func (v *IVirtualBox) CreateMachine(ctx context.Context, settingsFile, name string, groups []string, osTypeId string, flags string) (*IMachine, error) {
	req := &CreateMachineRequest{
		XMLName:     xml.Name{Space: NamespaceVBox, Local: "CreateMachine"},
		This:        v.ref,
		SettingsFile: settingsFile,
		Name:        name,
		Groups:      groups,
		OsTypeId:    osTypeId,
		Flags:       flags,
	}

	var resp CreateMachineResponse
	if err := v.client.CallSOAP(ctx, "IVirtualBox_CreateMachine", req, &resp); err != nil {
		return nil, err
	}

	return NewIMachine(v.client, resp.Return), nil
}

// OpenMachine 打开虚拟机
func (v *IVirtualBox) OpenMachine(ctx context.Context, location string) (*IMachine, error) {
	req := &OpenMachineRequest{
		XMLName:  xml.Name{Space: NamespaceVBox, Local: "OpenMachine"},
		This:     v.ref,
		Location: location,
	}

	var resp OpenMachineResponse
	if err := v.client.CallSOAP(ctx, "IVirtualBox_OpenMachine", req, &resp); err != nil {
		return nil, err
	}

	return NewIMachine(v.client, resp.Return), nil
}

// RegisterMachine 注册虚拟机
func (v *IVirtualBox) RegisterMachine(ctx context.Context, machine *IMachine) error {
	req := &RegisterMachineRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "RegisterMachine"},
		This:    v.ref,
		Machine: machine.GetRef(),
	}

	var resp RegisterMachineResponse
	return v.client.CallSOAP(ctx, "IVirtualBox_RegisterMachine", req, &resp)
}

// GetOSType 获取操作系统类型
func (v *IVirtualBox) GetOSType(ctx context.Context, id string) (*IGuestOSType, error) {
	req := &GetOSTypeRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "GetOSType"},
		This:    v.ref,
		Id:      id,
	}

	var resp GetOSTypeResponse
	if err := v.client.CallSOAP(ctx, "IVirtualBox_GetOSType", req, &resp); err != nil {
		return nil, err
	}

	return NewIGuestOSType(v.client, resp.Return), nil
}

// GetOSTypes 获取所有操作系统类型
func (v *IVirtualBox) GetOSTypes(ctx context.Context) ([]*IGuestOSType, error) {
	req := &GetOSTypesRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "GetOSTypes"},
		This:    v.ref,
	}

	var resp GetOSTypesResponse
	if err := v.client.CallSOAP(ctx, "IVirtualBox_GetOSTypes", req, &resp); err != nil {
		return nil, err
	}

	types := make([]*IGuestOSType, 0, len(resp.Return))
	for _, ref := range resp.Return {
		types = append(types, NewIGuestOSType(v.client, ref))
	}

	return types, nil
}

// GetHardDisks 获取所有硬盘
func (v *IVirtualBox) GetHardDisks(ctx context.Context) ([]*IMedium, error) {
	req := &GetHardDisksRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "GetHardDisks"},
		This:    v.ref,
	}

	var resp GetHardDisksResponse
	if err := v.client.CallSOAP(ctx, "IVirtualBox_GetHardDisks", req, &resp); err != nil {
		return nil, err
	}

	disks := make([]*IMedium, 0, len(resp.Return))
	for _, ref := range resp.Return {
		disks = append(disks, NewIMedium(v.client, ref))
	}

	return disks, nil
}

// GetDVDImages 获取所有 DVD 镜像
func (v *IVirtualBox) GetDVDImages(ctx context.Context) ([]*IMedium, error) {
	req := &GetDVDImagesRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "GetDVDImages"},
		This:    v.ref,
	}

	var resp GetDVDImagesResponse
	if err := v.client.CallSOAP(ctx, "IVirtualBox_GetDVDImages", req, &resp); err != nil {
		return nil, err
	}

	images := make([]*IMedium, 0, len(resp.Return))
	for _, ref := range resp.Return {
		images = append(images, NewIMedium(v.client, ref))
	}

	return images, nil
}

// GetFloppyImages 获取所有软盘镜像
func (v *IVirtualBox) GetFloppyImages(ctx context.Context) ([]*IMedium, error) {
	req := &GetFloppyImagesRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "GetFloppyImages"},
		This:    v.ref,
	}

	var resp GetFloppyImagesResponse
	if err := v.client.CallSOAP(ctx, "IVirtualBox_GetFloppyImages", req, &resp); err != nil {
		return nil, err
	}

	images := make([]*IMedium, 0, len(resp.Return))
	for _, ref := range resp.Return {
		images = append(images, NewIMedium(v.client, ref))
	}

	return images, nil
}

// FindMedium 查找存储介质
func (v *IVirtualBox) FindMedium(ctx context.Context, location string, deviceType int32) (*IMedium, error) {
	req := &FindMediumRequest{
		XMLName:    xml.Name{Space: NamespaceVBox, Local: "FindMedium"},
		This:       v.ref,
		Location:   location,
		DeviceType: deviceType,
	}

	var resp FindMediumResponse
	if err := v.client.CallSOAP(ctx, "IVirtualBox_FindMedium", req, &resp); err != nil {
		return nil, err
	}

	return NewIMedium(v.client, resp.Return), nil
}

// CreateHardDisk 创建硬盘
func (v *IVirtualBox) CreateHardDisk(ctx context.Context, format, location string, variant []int32) (*IProgress, error) {
	req := &CreateHardDiskRequest{
		XMLName:  xml.Name{Space: NamespaceVBox, Local: "CreateHardDisk"},
		This:     v.ref,
		Format:   format,
		Location: location,
		Variant:  variant,
	}

	var resp CreateHardDiskResponse
	if err := v.client.CallSOAP(ctx, "IVirtualBox_CreateHardDisk", req, &resp); err != nil {
		return nil, err
	}

	return NewIProgress(v.client, resp.Return), nil
}

// CreateDVDImage 创建 DVD 镜像
func (v *IVirtualBox) CreateDVDImage(ctx context.Context, location string, size int64, variant []int32) (*IProgress, error) {
	req := &CreateDVDImageRequest{
		XMLName:  xml.Name{Space: NamespaceVBox, Local: "CreateDVDImage"},
		This:     v.ref,
		Location: location,
		Size:     size,
		Variant:  variant,
	}

	var resp CreateDVDImageResponse
	if err := v.client.CallSOAP(ctx, "IVirtualBox_CreateDVDImage", req, &resp); err != nil {
		return nil, err
	}

	return NewIProgress(v.client, resp.Return), nil
}

// CreateFloppyImage 创建软盘镜像
func (v *IVirtualBox) CreateFloppyImage(ctx context.Context, location string) (*IProgress, error) {
	req := &CreateFloppyImageRequest{
		XMLName:  xml.Name{Space: NamespaceVBox, Local: "CreateFloppyImage"},
		This:     v.ref,
		Location: location,
	}

	var resp CreateFloppyImageResponse
	if err := v.client.CallSOAP(ctx, "IVirtualBox_CreateFloppyImage", req, &resp); err != nil {
		return nil, err
	}

	return NewIProgress(v.client, resp.Return), nil
}

// CloseMedium 关闭存储介质
func (v *IVirtualBox) CloseMedium(ctx context.Context, medium *IMedium, force bool) error {
	req := &CloseMediumRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "CloseMedium"},
		This:    v.ref,
		Medium:  medium.GetRef(),
		Force:   force,
	}

	var resp CloseMediumResponse
	return v.client.CallSOAP(ctx, "IVirtualBox_CloseMedium", req, &resp)
}

// CreateSession 创建会话
func (v *IVirtualBox) CreateSession(ctx context.Context) (*ISession, error) {
	req := &CreateSessionRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "CreateSession"},
		This:    v.ref,
	}

	var resp CreateSessionResponse
	if err := v.client.CallSOAP(ctx, "IVirtualBox_CreateSession", req, &resp); err != nil {
		return nil, err
	}

	return NewISession(v.client, resp.Return), nil
}

// GetExtraData 获取额外数据
func (v *IVirtualBox) GetExtraData(ctx context.Context, key string) (string, error) {
	req := &GetExtraDataRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "GetExtraData"},
		This:    v.ref,
		Key:     key,
	}

	var resp GetExtraDataResponse
	if err := v.client.CallSOAP(ctx, "IVirtualBox_GetExtraData", req, &resp); err != nil {
		return "", err
	}

	return resp.Return, nil
}

// SetExtraData 设置额外数据
func (v *IVirtualBox) SetExtraData(ctx context.Context, key, value string) error {
	req := &SetExtraDataRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "SetExtraData"},
		This:    v.ref,
		Key:     key,
		Value:   value,
	}

	var resp SetExtraDataResponse
	return v.client.CallSOAP(ctx, "IVirtualBox_SetExtraData", req, &resp)
}

// GetExtraDataKeys 获取所有额外数据键
func (v *IVirtualBox) GetExtraDataKeys(ctx context.Context) ([]string, error) {
	req := &GetExtraDataKeysRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "GetExtraDataKeys"},
		This:    v.ref,
	}

	var resp GetExtraDataKeysResponse
	if err := v.client.CallSOAP(ctx, "IVirtualBox_GetExtraDataKeys", req, &resp); err != nil {
		return nil, err
	}

	return resp.Return, nil
}

// ComposeMachineFilename 组合虚拟机文件名
func (v *IVirtualBox) ComposeMachineFilename(ctx context.Context, name, createFlags string) (string, error) {
	req := &ComposeMachineFilenameRequest{
		XMLName:     xml.Name{Space: NamespaceVBox, Local: "ComposeMachineFilename"},
		This:        v.ref,
		Name:        name,
		CreateFlags: createFlags,
	}

	var resp ComposeMachineFilenameResponse
	if err := v.client.CallSOAP(ctx, "IVirtualBox_ComposeMachineFilename", req, &resp); err != nil {
		return "", err
	}

	return resp.Return, nil
}

// GetMachineStates 批量获取虚拟机状态
func (v *IVirtualBox) GetMachineStates(ctx context.Context, machineIds []string) ([]int32, error) {
	req := &GetMachineStatesRequest{
		XMLName:    xml.Name{Space: NamespaceVBox, Local: "GetMachineStates"},
		This:       v.ref,
		MachineIds: machineIds,
	}

	var resp GetMachineStatesResponse
	if err := v.client.CallSOAP(ctx, "IVirtualBox_GetMachineStates", req, &resp); err != nil {
		return nil, err
	}

	return resp.Return, nil
}

// CheckFirmwarePresent 检查固件是否存在
func (v *IVirtualBox) CheckFirmwarePresent(ctx context.Context, firmwareType int32, version string) (bool, string, error) {
	req := &CheckFirmwarePresentRequest{
		XMLName:     xml.Name{Space: NamespaceVBox, Local: "CheckFirmwarePresent"},
		This:        v.ref,
		FirmwareType: firmwareType,
		Version:     version,
	}

	var resp CheckFirmwarePresentResponse
	if err := v.client.CallSOAP(ctx, "IVirtualBox_CheckFirmwarePresent", req, &resp); err != nil {
		return false, "", err
	}

	return resp.Found, resp.Location, nil
}

// GetGuestOSTypeDescription 获取操作系统类型描述
func (v *IVirtualBox) GetGuestOSTypeDescription(ctx context.Context, id string) (string, error) {
	req := &GetGuestOSTypeDescriptionRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "GetGuestOSTypeDescription"},
		This:    v.ref,
		Id:      id,
	}

	var resp GetGuestOSTypeDescriptionResponse
	if err := v.client.CallSOAP(ctx, "IVirtualBox_GetGuestOSTypeDescription", req, &resp); err != nil {
		return "", err
	}

	return resp.Return, nil
}

// 请求类型定义

type GetVersionRequest struct {
	XMLName xml.Name
	This    ManagedObjectRef `xml:"_this"`
}

type GetVersionRevRequest struct {
	XMLName xml.Name
	This    ManagedObjectRef `xml:"_this"`
}

type GetAPIVersionRequest struct {
	XMLName xml.Name
	This    ManagedObjectRef `xml:"_this"`
}

type GetHostRequest struct {
	XMLName xml.Name
	This    ManagedObjectRef `xml:"_this"`
}

type GetSystemPropertiesRequest struct {
	XMLName xml.Name
	This    ManagedObjectRef `xml:"_this"`
}

type GetMachinesRequest struct {
	XMLName xml.Name
	This    ManagedObjectRef `xml:"_this"`
}

type GetMachineRequest struct {
	XMLName xml.Name
	This    ManagedObjectRef `xml:"_this"`
	Id      string `xml:"id"`
}

type FindMachineRequest struct {
	XMLName xml.Name
	This    ManagedObjectRef `xml:"_this"`
	Name    string `xml:"name"`
}

type CreateMachineRequest struct {
	XMLName    xml.Name
	This       ManagedObjectRef `xml:"_this"`
	SettingsFile string         `xml:"settingsFile"`
	Name       string           `xml:"name"`
	Groups     []string         `xml:"groups"`
	OsTypeId   string           `xml:"osTypeId"`
	Flags      string           `xml:"flags"`
}

type OpenMachineRequest struct {
	XMLName  xml.Name
	This     ManagedObjectRef `xml:"_this"`
	Location string           `xml:"location"`
}

type RegisterMachineRequest struct {
	XMLName xml.Name
	This    ManagedObjectRef   `xml:"_this"`
	Machine ManagedObjectRef `xml:"machine"`
}

type GetOSTypeRequest struct {
	XMLName xml.Name
	This    ManagedObjectRef `xml:"_this"`
	Id      string           `xml:"id"`
}

type GetOSTypesRequest struct {
	XMLName xml.Name
	This    ManagedObjectRef `xml:"_this"`
}

type GetHardDisksRequest struct {
	XMLName xml.Name
	This    ManagedObjectRef `xml:"_this"`
}

type GetDVDImagesRequest struct {
	XMLName xml.Name
	This    ManagedObjectRef `xml:"_this"`
}

type GetFloppyImagesRequest struct {
	XMLName xml.Name
	This    ManagedObjectRef `xml:"_this"`
}

type FindMediumRequest struct {
	XMLName    xml.Name
	This       ManagedObjectRef `xml:"_this"`
	Location   string           `xml:"location"`
	DeviceType int32            `xml:"deviceType"`
}

type CreateHardDiskRequest struct {
	XMLName  xml.Name
	This     ManagedObjectRef `xml:"_this"`
	Format   string           `xml:"format"`
	Location string           `xml:"location"`
	Variant  []int32          `xml:"variant"`
}

type CreateDVDImageRequest struct {
	XMLName  xml.Name
	This     ManagedObjectRef `xml:"_this"`
	Location string           `xml:"location"`
	Size     int64            `xml:"size"`
	Variant  []int32          `xml:"variant"`
}

type CreateFloppyImageRequest struct {
	XMLName  xml.Name
	This     ManagedObjectRef `xml:"_this"`
	Location string           `xml:"location"`
}

type CloseMediumRequest struct {
	XMLName xml.Name
	This    ManagedObjectRef `xml:"_this"`
	Medium  ManagedObjectRef `xml:"medium"`
	Force   bool             `xml:"force"`
}

type CreateSessionRequest struct {
	XMLName xml.Name
	This    ManagedObjectRef `xml:"_this"`
}

type GetExtraDataRequest struct {
	XMLName xml.Name
	This    ManagedObjectRef `xml:"_this"`
	Key     string           `xml:"key"`
}

type SetExtraDataRequest struct {
	XMLName xml.Name
	This    ManagedObjectRef `xml:"_this"`
	Key     string           `xml:"key"`
	Value   string           `xml:"value"`
}

type GetExtraDataKeysRequest struct {
	XMLName xml.Name
	This    ManagedObjectRef `xml:"_this"`
}

type ComposeMachineFilenameRequest struct {
	XMLName     xml.Name
	This        ManagedObjectRef `xml:"_this"`
	Name        string           `xml:"name"`
	CreateFlags string           `xml:"createFlags"`
}

type GetMachineStatesRequest struct {
	XMLName    xml.Name
	This       ManagedObjectRef `xml:"_this"`
	MachineIds []string         `xml:"machineIds"`
}

type CheckFirmwarePresentRequest struct {
	XMLName      xml.Name
	This         ManagedObjectRef `xml:"_this"`
	FirmwareType int32            `xml:"firmwareType"`
	Version      string           `xml:"version"`
}

type GetGuestOSTypeDescriptionRequest struct {
	XMLName xml.Name
	This    ManagedObjectRef `xml:"_this"`
	Id      string           `xml:"id"`
}

// 响应类型定义（补充）

type GetExtraDataResponse struct {
	XMLName xml.Name `xml:"GetExtraDataResponse"`
	Return  string   `xml:"return"`
}

type SetExtraDataResponse struct {
	XMLName xml.Name `xml:"SetExtraDataResponse"`
}

type GetExtraDataKeysResponse struct {
	XMLName xml.Name `xml:"GetExtraDataKeysResponse"`
	Return  []string `xml:"return"`
}

type ComposeMachineFilenameResponse struct {
	XMLName xml.Name `xml:"ComposeMachineFilenameResponse"`
	Return  string   `xml:"return"`
}

type GetMachineStatesResponse struct {
	XMLName xml.Name `xml:"GetMachineStatesResponse"`
	Return  []int32  `xml:"return"`
}

type CheckFirmwarePresentResponse struct {
	XMLName  xml.Name `xml:"CheckFirmwarePresentResponse"`
	Found    bool     `xml:"found"`
	Location string   `xml:"location"`
}

type GetGuestOSTypeDescriptionResponse struct {
	XMLName xml.Name `xml:"GetGuestOSTypeDescriptionResponse"`
	Return  string   `xml:"return"`
}


// IGuestOSType 客户机操作系统类型接口
type IGuestOSType struct {
	client *Client
	ref    ManagedObjectRef
}

// NewIGuestOSType 创建 IGuestOSType 实例
func NewIGuestOSType(client *Client, ref ManagedObjectRef) *IGuestOSType {
	return &IGuestOSType{client: client, ref: ref}
}

// GetRef 获取对象引用
func (g *IGuestOSType) GetRef() ManagedObjectRef {
	return g.ref
}

// GetId 获取操作系统类型 ID
func (g *IGuestOSType) GetId(ctx context.Context) (string, error) {
	req := &GetOSTypeIDRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "GetId"},
		This:    g.ref,
	}
	var resp GetOSTypeIDResponse
	if err := g.client.CallSOAP(ctx, "IGuestOSType_GetId", req, &resp); err != nil {
		return "", err
	}
	return resp.Return, nil
}

// GetDescription 获取描述
func (g *IGuestOSType) GetDescription(ctx context.Context) (string, error) {
	req := &GetOSTypeDescriptionRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "GetDescription"},
		This:    g.ref,
	}
	var resp GetOSTypeDescriptionResponse
	if err := g.client.CallSOAP(ctx, "IGuestOSType_GetDescription", req, &resp); err != nil {
		return "", err
	}
	return resp.Return, nil
}

// GetFamilyId 获取家族 ID
func (g *IGuestOSType) GetFamilyId(ctx context.Context) (string, error) {
	req := &GetOSTypeFamilyIdRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "GetFamilyId"},
		This:    g.ref,
	}
	var resp GetOSTypeFamilyIdResponse
	if err := g.client.CallSOAP(ctx, "IGuestOSType_GetFamilyId", req, &resp); err != nil {
		return "", err
	}
	return resp.Return, nil
}

// GetFamilyDescription 获取家族描述
func (g *IGuestOSType) GetFamilyDescription(ctx context.Context) (string, error) {
	req := &GetOSTypeFamilyDescriptionRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "GetFamilyDescription"},
		This:    g.ref,
	}
	var resp GetOSTypeFamilyDescriptionResponse
	if err := g.client.CallSOAP(ctx, "IGuestOSType_GetFamilyDescription", req, &resp); err != nil {
		return "", err
	}
	return resp.Return, nil
}

// GetIs64Bit 获取是否 64 位
func (g *IGuestOSType) GetIs64Bit(ctx context.Context) (bool, error) {
	req := &GetOSTypeIs64BitRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "GetIs64Bit"},
		This:    g.ref,
	}
	var resp GetOSTypeIs64BitResponse
	if err := g.client.CallSOAP(ctx, "IGuestOSType_GetIs64Bit", req, &resp); err != nil {
		return false, err
	}
	return resp.Return, nil
}

// GetRecommendedRAM 获取推荐内存
func (g *IGuestOSType) GetRecommendedRAM(ctx context.Context) (uint32, error) {
	req := &GetOSTypeRecommendedRAMRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "GetRecommendedRAM"},
		This:    g.ref,
	}
	var resp GetOSTypeRecommendedRAMResponse
	if err := g.client.CallSOAP(ctx, "IGuestOSType_GetRecommendedRAM", req, &resp); err != nil {
		return 0, err
	}
	return resp.Return, nil
}

// GetRecommendedVRAM 获取推荐显存
func (g *IGuestOSType) GetRecommendedVRAM(ctx context.Context) (uint32, error) {
	req := &GetOSTypeRecommendedVRAMRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "GetRecommendedVRAM"},
		This:    g.ref,
	}
	var resp GetOSTypeRecommendedVRAMResponse
	if err := g.client.CallSOAP(ctx, "IGuestOSType_GetRecommendedVRAM", req, &resp); err != nil {
		return 0, err
	}
	return resp.Return, nil
}

// GetRecommendedHDD 获取推荐硬盘
func (g *IGuestOSType) GetRecommendedHDD(ctx context.Context) (uint64, error) {
	req := &GetOSTypeRecommendedHDDRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "GetRecommendedHDD"},
		This:    g.ref,
	}
	var resp GetOSTypeRecommendedHDDResponse
	if err := g.client.CallSOAP(ctx, "IGuestOSType_GetRecommendedHDD", req, &resp); err != nil {
		return 0, err
	}
	return resp.Return, nil
}

// IMedium 存储介质接口
type IMedium struct {
	client *Client
	ref    ManagedObjectRef
}

// NewIMedium 创建 IMedium 实例
func NewIMedium(client *Client, ref ManagedObjectRef) *IMedium {
	return &IMedium{client: client, ref: ref}
}

// GetRef 获取对象引用
func (m *IMedium) GetRef() ManagedObjectRef {
	return m.ref
}

// GetId 获取介质 ID
func (m *IMedium) GetId(ctx context.Context) (string, error) {
	req := &GetMediumIdRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "GetId"},
		This:    m.ref,
	}
	var resp GetMediumIdResponse
	if err := m.client.CallSOAP(ctx, "IMedium_GetId", req, &resp); err != nil {
		return "", err
	}
	return resp.Return, nil
}

// GetLocation 获取位置
func (m *IMedium) GetLocation(ctx context.Context) (string, error) {
	req := &GetMediumLocationRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "GetLocation"},
		This:    m.ref,
	}
	var resp GetMediumLocationResponse
	if err := m.client.CallSOAP(ctx, "IMedium_GetLocation", req, &resp); err != nil {
		return "", err
	}
	return resp.Return, nil
}

// GetFormat 获取格式
func (m *IMedium) GetFormat(ctx context.Context) (string, error) {
	req := &GetMediumFormatRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "GetFormat"},
		This:    m.ref,
	}
	var resp GetMediumFormatResponse
	if err := m.client.CallSOAP(ctx, "IMedium_GetFormat", req, &resp); err != nil {
		return "", err
	}
	return resp.Return, nil
}

// GetSize 获取大小
func (m *IMedium) GetSize(ctx context.Context) (uint64, error) {
	req := &GetMediumSizeRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "GetSize"},
		This:    m.ref,
	}
	var resp GetMediumSizeResponse
	if err := m.client.CallSOAP(ctx, "IMedium_GetSize", req, &resp); err != nil {
		return 0, err
	}
	return resp.Return, nil
}

// GetType 获取类型
func (m *IMedium) GetType(ctx context.Context) (string, error) {
	req := &GetMediumTypeRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "GetType"},
		This:    m.ref,
	}
	var resp GetMediumTypeResponse
	if err := m.client.CallSOAP(ctx, "IMedium_GetType", req, &resp); err != nil {
		return "", err
	}
	return resp.Return, nil
}

// INetworkAdapter 网络适配器接口
type INetworkAdapter struct {
	client *Client
	ref    ManagedObjectRef
}

// NewINetworkAdapter 创建 INetworkAdapter 实例
func NewINetworkAdapter(client *Client, ref ManagedObjectRef) *INetworkAdapter {
	return &INetworkAdapter{client: client, ref: ref}
}

// GetRef 获取对象引用
func (n *INetworkAdapter) GetRef() ManagedObjectRef {
	return n.ref
}

// GetSlot 获取插槽
func (n *INetworkAdapter) GetSlot(ctx context.Context) (uint32, error) {
	req := &GetNetworkAdapterSlotRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "GetSlot"},
		This:    n.ref,
	}
	var resp GetNetworkAdapterSlotResponse
	if err := n.client.CallSOAP(ctx, "INetworkAdapter_GetSlot", req, &resp); err != nil {
		return 0, err
	}
	return resp.Return, nil
}

// GetEnabled 获取启用状态
func (n *INetworkAdapter) GetEnabled(ctx context.Context) (bool, error) {
	req := &GetNetworkAdapterEnabledRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "GetEnabled"},
		This:    n.ref,
	}
	var resp GetNetworkAdapterEnabledResponse
	if err := n.client.CallSOAP(ctx, "INetworkAdapter_GetEnabled", req, &resp); err != nil {
		return false, err
	}
	return resp.Return, nil
}

// GetType 获取类型
func (n *INetworkAdapter) GetType(ctx context.Context) (string, error) {
	req := &GetNetworkAdapterTypeRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "GetType"},
		This:    n.ref,
	}
	var resp GetNetworkAdapterTypeResponse
	if err := n.client.CallSOAP(ctx, "INetworkAdapter_GetType", req, &resp); err != nil {
		return "", err
	}
	return resp.Return, nil
}

// GetAttachmentType 获取连接类型
func (n *INetworkAdapter) GetAttachmentType(ctx context.Context) (int32, error) {
	req := &GetNetworkAdapterAttachmentTypeRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "GetAttachmentType"},
		This:    n.ref,
	}
	var resp GetNetworkAdapterAttachmentTypeResponse
	if err := n.client.CallSOAP(ctx, "INetworkAdapter_GetAttachmentType", req, &resp); err != nil {
		return 0, err
	}
	return resp.Return, nil
}

// GetMACAddress 获取 MAC 地址
func (n *INetworkAdapter) GetMACAddress(ctx context.Context) (string, error) {
	req := &GetNetworkAdapterMACAddressRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "GetMACAddress"},
		This:    n.ref,
	}
	var resp GetNetworkAdapterMACAddressResponse
	if err := n.client.CallSOAP(ctx, "INetworkAdapter_GetMACAddress", req, &resp); err != nil {
		return "", err
	}
	return resp.Return, nil
}

// GetCableConnected 获取网线连接状态
func (n *INetworkAdapter) GetCableConnected(ctx context.Context) (bool, error) {
	req := &GetNetworkAdapterCableConnectedRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "GetCableConnected"},
		This:    n.ref,
	}
	var resp GetNetworkAdapterCableConnectedResponse
	if err := n.client.CallSOAP(ctx, "INetworkAdapter_GetCableConnected", req, &resp); err != nil {
		return false, err
	}
	return resp.Return, nil
}

// IStorageController 存储控制器接口
type IStorageController struct {
	client *Client
	ref    ManagedObjectRef
}

// NewIStorageController 创建 IStorageController 实例
func NewIStorageController(client *Client, ref ManagedObjectRef) *IStorageController {
	return &IStorageController{client: client, ref: ref}
}

// GetRef 获取对象引用
func (s *IStorageController) GetRef() ManagedObjectRef {
	return s.ref
}

// GetName 获取名称
func (s *IStorageController) GetName(ctx context.Context) (string, error) {
	req := &GetStorageControllerNameRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "GetName"},
		This:    s.ref,
	}
	var resp GetStorageControllerNameResponse
	if err := s.client.CallSOAP(ctx, "IStorageController_GetName", req, &resp); err != nil {
		return "", err
	}
	return resp.Return, nil
}

// GetMaxPortCount 获取最大端口数
func (s *IStorageController) GetMaxPortCount(ctx context.Context) (int32, error) {
	req := &GetStorageControllerMaxPortCountRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "GetMaxPortCount"},
		This:    s.ref,
	}
	var resp GetStorageControllerMaxPortCountResponse
	if err := s.client.CallSOAP(ctx, "IStorageController_GetMaxPortCount", req, &resp); err != nil {
		return 0, err
	}
	return resp.Return, nil
}

// GetBus 获取总线类型
func (s *IStorageController) GetBus(ctx context.Context) (int32, error) {
	req := &GetStorageControllerBusRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "GetBus"},
		This:    s.ref,
	}
	var resp GetStorageControllerBusResponse
	if err := s.client.CallSOAP(ctx, "IStorageController_GetBus", req, &resp); err != nil {
		return 0, err
	}
	return resp.Return, nil
}

// GetControllerType 获取控制器类型
func (s *IStorageController) GetControllerType(ctx context.Context) (int32, error) {
	req := &GetStorageControllerControllerTypeRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "GetControllerType"},
		This:    s.ref,
	}
	var resp GetStorageControllerControllerTypeResponse
	if err := s.client.CallSOAP(ctx, "IStorageController_GetControllerType", req, &resp); err != nil {
		return 0, err
	}
	return resp.Return, nil
}

// GetBootable 获取是否可启动
func (s *IStorageController) GetBootable(ctx context.Context) (bool, error) {
	req := &GetStorageControllerBootableRequest{
		XMLName: xml.Name{Space: NamespaceVBox, Local: "GetBootable"},
		This:    s.ref,
	}
	var resp GetStorageControllerBootableResponse
	if err := s.client.CallSOAP(ctx, "IStorageController_GetBootable", req, &resp); err != nil {
		return false, err
	}
	return resp.Return, nil
}
