package resultsv1

import (
	_ "github.com/grpc-ecosystem/grpc-gateway/v2/protoc-gen-openapiv2/options"
	_ "google.golang.org/genproto/googleapis/api/annotations"
	protoreflect "google.golang.org/protobuf/reflect/protoreflect"
	protoimpl "google.golang.org/protobuf/runtime/protoimpl"
	structpb "google.golang.org/protobuf/types/known/structpb"
	reflect "reflect"
	sync "sync"
	unsafe "unsafe"
)

const (
	_ = protoimpl.EnforceVersion(20 - protoimpl.MinVersion)

	_ = protoimpl.EnforceVersion(protoimpl.MaxVersion - 20)
)

type BookingStatus int32

const (
	BookingStatus_BOOKING_STATUS_UNSPECIFIED BookingStatus = 0
	BookingStatus_BOOKING_STATUS_ACTIVE      BookingStatus = 1
	BookingStatus_BOOKING_STATUS_CANCELLED   BookingStatus = 2
)

var (
	BookingStatus_name = map[int32]string{
		0: "BOOKING_STATUS_UNSPECIFIED",
		1: "BOOKING_STATUS_ACTIVE",
		2: "BOOKING_STATUS_CANCELLED",
	}
	BookingStatus_value = map[string]int32{
		"BOOKING_STATUS_UNSPECIFIED": 0,
		"BOOKING_STATUS_ACTIVE":      1,
		"BOOKING_STATUS_CANCELLED":   2,
	}
)

func (x BookingStatus) Enum() *BookingStatus {
	p := new(BookingStatus)
	*p = x
	return p
}

func (x BookingStatus) String() string {
	return protoimpl.X.EnumStringOf(x.Descriptor(), protoreflect.EnumNumber(x))
}

func (BookingStatus) Descriptor() protoreflect.EnumDescriptor {
	return file_nii_results_v1_results_proto_enumTypes[0].Descriptor()
}

func (BookingStatus) Type() protoreflect.EnumType {
	return &file_nii_results_v1_results_proto_enumTypes[0]
}

func (x BookingStatus) Number() protoreflect.EnumNumber {
	return protoreflect.EnumNumber(x)
}

func (BookingStatus) EnumDescriptor() ([]byte, []int) {
	return file_nii_results_v1_results_proto_rawDescGZIP(), []int{0}
}

type ExperimentStatus int32

const (
	ExperimentStatus_EXPERIMENT_STATUS_UNSPECIFIED ExperimentStatus = 0
	ExperimentStatus_EXPERIMENT_STATUS_PLANNED     ExperimentStatus = 1
	ExperimentStatus_EXPERIMENT_STATUS_RUNNING     ExperimentStatus = 2
	ExperimentStatus_EXPERIMENT_STATUS_COMPLETED   ExperimentStatus = 3
	ExperimentStatus_EXPERIMENT_STATUS_FAILED      ExperimentStatus = 4
)

var (
	ExperimentStatus_name = map[int32]string{
		0: "EXPERIMENT_STATUS_UNSPECIFIED",
		1: "EXPERIMENT_STATUS_PLANNED",
		2: "EXPERIMENT_STATUS_RUNNING",
		3: "EXPERIMENT_STATUS_COMPLETED",
		4: "EXPERIMENT_STATUS_FAILED",
	}
	ExperimentStatus_value = map[string]int32{
		"EXPERIMENT_STATUS_UNSPECIFIED": 0,
		"EXPERIMENT_STATUS_PLANNED":     1,
		"EXPERIMENT_STATUS_RUNNING":     2,
		"EXPERIMENT_STATUS_COMPLETED":   3,
		"EXPERIMENT_STATUS_FAILED":      4,
	}
)

func (x ExperimentStatus) Enum() *ExperimentStatus {
	p := new(ExperimentStatus)
	*p = x
	return p
}

func (x ExperimentStatus) String() string {
	return protoimpl.X.EnumStringOf(x.Descriptor(), protoreflect.EnumNumber(x))
}

func (ExperimentStatus) Descriptor() protoreflect.EnumDescriptor {
	return file_nii_results_v1_results_proto_enumTypes[1].Descriptor()
}

func (ExperimentStatus) Type() protoreflect.EnumType {
	return &file_nii_results_v1_results_proto_enumTypes[1]
}

func (x ExperimentStatus) Number() protoreflect.EnumNumber {
	return protoreflect.EnumNumber(x)
}

func (ExperimentStatus) EnumDescriptor() ([]byte, []int) {
	return file_nii_results_v1_results_proto_rawDescGZIP(), []int{1}
}

type Visibility int32

const (
	Visibility_VISIBILITY_UNSPECIFIED Visibility = 0

	Visibility_VISIBILITY_PUBLIC Visibility = 1

	Visibility_VISIBILITY_PRIVATE Visibility = 2
)

var (
	Visibility_name = map[int32]string{
		0: "VISIBILITY_UNSPECIFIED",
		1: "VISIBILITY_PUBLIC",
		2: "VISIBILITY_PRIVATE",
	}
	Visibility_value = map[string]int32{
		"VISIBILITY_UNSPECIFIED": 0,
		"VISIBILITY_PUBLIC":      1,
		"VISIBILITY_PRIVATE":     2,
	}
)

func (x Visibility) Enum() *Visibility {
	p := new(Visibility)
	*p = x
	return p
}

func (x Visibility) String() string {
	return protoimpl.X.EnumStringOf(x.Descriptor(), protoreflect.EnumNumber(x))
}

func (Visibility) Descriptor() protoreflect.EnumDescriptor {
	return file_nii_results_v1_results_proto_enumTypes[2].Descriptor()
}

func (Visibility) Type() protoreflect.EnumType {
	return &file_nii_results_v1_results_proto_enumTypes[2]
}

func (x Visibility) Number() protoreflect.EnumNumber {
	return protoreflect.EnumNumber(x)
}

func (Visibility) EnumDescriptor() ([]byte, []int) {
	return file_nii_results_v1_results_proto_rawDescGZIP(), []int{2}
}

type Lab struct {
	state protoimpl.MessageState `protogen:"open.v1"`

	Id            string   `protobuf:"bytes,1,opt,name=id,proto3" json:"id,omitempty"`
	Name          string   `protobuf:"bytes,2,opt,name=name,proto3" json:"name,omitempty"`
	Building      string   `protobuf:"bytes,3,opt,name=building,proto3" json:"building,omitempty"`
	Capacity      int32    `protobuf:"varint,4,opt,name=capacity,proto3" json:"capacity,omitempty"`
	Equipment     []string `protobuf:"bytes,5,rep,name=equipment,proto3" json:"equipment,omitempty"`
	Description   string   `protobuf:"bytes,6,opt,name=description,proto3" json:"description,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *Lab) Reset() {
	*x = Lab{}
	mi := &file_nii_results_v1_results_proto_msgTypes[0]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *Lab) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*Lab) ProtoMessage() {}

func (x *Lab) ProtoReflect() protoreflect.Message {
	mi := &file_nii_results_v1_results_proto_msgTypes[0]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*Lab) Descriptor() ([]byte, []int) {
	return file_nii_results_v1_results_proto_rawDescGZIP(), []int{0}
}

func (x *Lab) GetId() string {
	if x != nil {
		return x.Id
	}
	return ""
}

func (x *Lab) GetName() string {
	if x != nil {
		return x.Name
	}
	return ""
}

func (x *Lab) GetBuilding() string {
	if x != nil {
		return x.Building
	}
	return ""
}

func (x *Lab) GetCapacity() int32 {
	if x != nil {
		return x.Capacity
	}
	return 0
}

func (x *Lab) GetEquipment() []string {
	if x != nil {
		return x.Equipment
	}
	return nil
}

func (x *Lab) GetDescription() string {
	if x != nil {
		return x.Description
	}
	return ""
}

type Booking struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	Id            string                 `protobuf:"bytes,1,opt,name=id,proto3" json:"id,omitempty"`
	LabId         string                 `protobuf:"bytes,2,opt,name=lab_id,json=labId,proto3" json:"lab_id,omitempty"`
	OwnerId       string                 `protobuf:"bytes,3,opt,name=owner_id,json=ownerId,proto3" json:"owner_id,omitempty"`
	OwnerUsername string                 `protobuf:"bytes,4,opt,name=owner_username,json=ownerUsername,proto3" json:"owner_username,omitempty"`

	StartTime string `protobuf:"bytes,5,opt,name=start_time,json=startTime,proto3" json:"start_time,omitempty"`
	EndTime   string `protobuf:"bytes,6,opt,name=end_time,json=endTime,proto3" json:"end_time,omitempty"`
	Purpose   string `protobuf:"bytes,7,opt,name=purpose,proto3" json:"purpose,omitempty"`

	AccessNote string        `protobuf:"bytes,8,opt,name=access_note,json=accessNote,proto3" json:"access_note,omitempty"`
	Status     BookingStatus `protobuf:"varint,9,opt,name=status,proto3,enum=nii.results.v1.BookingStatus" json:"status,omitempty"`

	CreatedAt string `protobuf:"bytes,10,opt,name=created_at,json=createdAt,proto3" json:"created_at,omitempty"`

	LabName       string `protobuf:"bytes,11,opt,name=lab_name,json=labName,proto3" json:"lab_name,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *Booking) Reset() {
	*x = Booking{}
	mi := &file_nii_results_v1_results_proto_msgTypes[1]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *Booking) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*Booking) ProtoMessage() {}

func (x *Booking) ProtoReflect() protoreflect.Message {
	mi := &file_nii_results_v1_results_proto_msgTypes[1]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*Booking) Descriptor() ([]byte, []int) {
	return file_nii_results_v1_results_proto_rawDescGZIP(), []int{1}
}

func (x *Booking) GetId() string {
	if x != nil {
		return x.Id
	}
	return ""
}

func (x *Booking) GetLabId() string {
	if x != nil {
		return x.LabId
	}
	return ""
}

func (x *Booking) GetOwnerId() string {
	if x != nil {
		return x.OwnerId
	}
	return ""
}

func (x *Booking) GetOwnerUsername() string {
	if x != nil {
		return x.OwnerUsername
	}
	return ""
}

func (x *Booking) GetStartTime() string {
	if x != nil {
		return x.StartTime
	}
	return ""
}

func (x *Booking) GetEndTime() string {
	if x != nil {
		return x.EndTime
	}
	return ""
}

func (x *Booking) GetPurpose() string {
	if x != nil {
		return x.Purpose
	}
	return ""
}

func (x *Booking) GetAccessNote() string {
	if x != nil {
		return x.AccessNote
	}
	return ""
}

func (x *Booking) GetStatus() BookingStatus {
	if x != nil {
		return x.Status
	}
	return BookingStatus_BOOKING_STATUS_UNSPECIFIED
}

func (x *Booking) GetCreatedAt() string {
	if x != nil {
		return x.CreatedAt
	}
	return ""
}

func (x *Booking) GetLabName() string {
	if x != nil {
		return x.LabName
	}
	return ""
}

type BusySlot struct {
	state     protoimpl.MessageState `protogen:"open.v1"`
	StartTime string                 `protobuf:"bytes,1,opt,name=start_time,json=startTime,proto3" json:"start_time,omitempty"`
	EndTime   string                 `protobuf:"bytes,2,opt,name=end_time,json=endTime,proto3" json:"end_time,omitempty"`

	Mine          bool `protobuf:"varint,3,opt,name=mine,proto3" json:"mine,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *BusySlot) Reset() {
	*x = BusySlot{}
	mi := &file_nii_results_v1_results_proto_msgTypes[2]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *BusySlot) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*BusySlot) ProtoMessage() {}

func (x *BusySlot) ProtoReflect() protoreflect.Message {
	mi := &file_nii_results_v1_results_proto_msgTypes[2]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*BusySlot) Descriptor() ([]byte, []int) {
	return file_nii_results_v1_results_proto_rawDescGZIP(), []int{2}
}

func (x *BusySlot) GetStartTime() string {
	if x != nil {
		return x.StartTime
	}
	return ""
}

func (x *BusySlot) GetEndTime() string {
	if x != nil {
		return x.EndTime
	}
	return ""
}

func (x *BusySlot) GetMine() bool {
	if x != nil {
		return x.Mine
	}
	return false
}

type ListLabsRequest struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *ListLabsRequest) Reset() {
	*x = ListLabsRequest{}
	mi := &file_nii_results_v1_results_proto_msgTypes[3]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *ListLabsRequest) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*ListLabsRequest) ProtoMessage() {}

func (x *ListLabsRequest) ProtoReflect() protoreflect.Message {
	mi := &file_nii_results_v1_results_proto_msgTypes[3]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*ListLabsRequest) Descriptor() ([]byte, []int) {
	return file_nii_results_v1_results_proto_rawDescGZIP(), []int{3}
}

type ListLabsResponse struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	Labs          []*Lab                 `protobuf:"bytes,1,rep,name=labs,proto3" json:"labs,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *ListLabsResponse) Reset() {
	*x = ListLabsResponse{}
	mi := &file_nii_results_v1_results_proto_msgTypes[4]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *ListLabsResponse) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*ListLabsResponse) ProtoMessage() {}

func (x *ListLabsResponse) ProtoReflect() protoreflect.Message {
	mi := &file_nii_results_v1_results_proto_msgTypes[4]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*ListLabsResponse) Descriptor() ([]byte, []int) {
	return file_nii_results_v1_results_proto_rawDescGZIP(), []int{4}
}

func (x *ListLabsResponse) GetLabs() []*Lab {
	if x != nil {
		return x.Labs
	}
	return nil
}

type GetLabRequest struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	LabId         string                 `protobuf:"bytes,1,opt,name=lab_id,json=labId,proto3" json:"lab_id,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *GetLabRequest) Reset() {
	*x = GetLabRequest{}
	mi := &file_nii_results_v1_results_proto_msgTypes[5]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *GetLabRequest) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*GetLabRequest) ProtoMessage() {}

func (x *GetLabRequest) ProtoReflect() protoreflect.Message {
	mi := &file_nii_results_v1_results_proto_msgTypes[5]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*GetLabRequest) Descriptor() ([]byte, []int) {
	return file_nii_results_v1_results_proto_rawDescGZIP(), []int{5}
}

func (x *GetLabRequest) GetLabId() string {
	if x != nil {
		return x.LabId
	}
	return ""
}

type GetLabScheduleRequest struct {
	state protoimpl.MessageState `protogen:"open.v1"`
	LabId string                 `protobuf:"bytes,1,opt,name=lab_id,json=labId,proto3" json:"lab_id,omitempty"`

	From          string `protobuf:"bytes,2,opt,name=from,proto3" json:"from,omitempty"`
	To            string `protobuf:"bytes,3,opt,name=to,proto3" json:"to,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *GetLabScheduleRequest) Reset() {
	*x = GetLabScheduleRequest{}
	mi := &file_nii_results_v1_results_proto_msgTypes[6]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *GetLabScheduleRequest) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*GetLabScheduleRequest) ProtoMessage() {}

func (x *GetLabScheduleRequest) ProtoReflect() protoreflect.Message {
	mi := &file_nii_results_v1_results_proto_msgTypes[6]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*GetLabScheduleRequest) Descriptor() ([]byte, []int) {
	return file_nii_results_v1_results_proto_rawDescGZIP(), []int{6}
}

func (x *GetLabScheduleRequest) GetLabId() string {
	if x != nil {
		return x.LabId
	}
	return ""
}

func (x *GetLabScheduleRequest) GetFrom() string {
	if x != nil {
		return x.From
	}
	return ""
}

func (x *GetLabScheduleRequest) GetTo() string {
	if x != nil {
		return x.To
	}
	return ""
}

type GetLabScheduleResponse struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	LabId         string                 `protobuf:"bytes,1,opt,name=lab_id,json=labId,proto3" json:"lab_id,omitempty"`
	Busy          []*BusySlot            `protobuf:"bytes,2,rep,name=busy,proto3" json:"busy,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *GetLabScheduleResponse) Reset() {
	*x = GetLabScheduleResponse{}
	mi := &file_nii_results_v1_results_proto_msgTypes[7]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *GetLabScheduleResponse) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*GetLabScheduleResponse) ProtoMessage() {}

func (x *GetLabScheduleResponse) ProtoReflect() protoreflect.Message {
	mi := &file_nii_results_v1_results_proto_msgTypes[7]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*GetLabScheduleResponse) Descriptor() ([]byte, []int) {
	return file_nii_results_v1_results_proto_rawDescGZIP(), []int{7}
}

func (x *GetLabScheduleResponse) GetLabId() string {
	if x != nil {
		return x.LabId
	}
	return ""
}

func (x *GetLabScheduleResponse) GetBusy() []*BusySlot {
	if x != nil {
		return x.Busy
	}
	return nil
}

type CreateBookingRequest struct {
	state protoimpl.MessageState `protogen:"open.v1"`
	LabId string                 `protobuf:"bytes,1,opt,name=lab_id,json=labId,proto3" json:"lab_id,omitempty"`

	StartTime string `protobuf:"bytes,2,opt,name=start_time,json=startTime,proto3" json:"start_time,omitempty"`

	EndTime string `protobuf:"bytes,3,opt,name=end_time,json=endTime,proto3" json:"end_time,omitempty"`

	Purpose string `protobuf:"bytes,4,opt,name=purpose,proto3" json:"purpose,omitempty"`

	AccessNote    string `protobuf:"bytes,5,opt,name=access_note,json=accessNote,proto3" json:"access_note,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *CreateBookingRequest) Reset() {
	*x = CreateBookingRequest{}
	mi := &file_nii_results_v1_results_proto_msgTypes[8]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *CreateBookingRequest) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*CreateBookingRequest) ProtoMessage() {}

func (x *CreateBookingRequest) ProtoReflect() protoreflect.Message {
	mi := &file_nii_results_v1_results_proto_msgTypes[8]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*CreateBookingRequest) Descriptor() ([]byte, []int) {
	return file_nii_results_v1_results_proto_rawDescGZIP(), []int{8}
}

func (x *CreateBookingRequest) GetLabId() string {
	if x != nil {
		return x.LabId
	}
	return ""
}

func (x *CreateBookingRequest) GetStartTime() string {
	if x != nil {
		return x.StartTime
	}
	return ""
}

func (x *CreateBookingRequest) GetEndTime() string {
	if x != nil {
		return x.EndTime
	}
	return ""
}

func (x *CreateBookingRequest) GetPurpose() string {
	if x != nil {
		return x.Purpose
	}
	return ""
}

func (x *CreateBookingRequest) GetAccessNote() string {
	if x != nil {
		return x.AccessNote
	}
	return ""
}

type ListMyBookingsRequest struct {
	state protoimpl.MessageState `protogen:"open.v1"`

	Limit         int32 `protobuf:"varint,1,opt,name=limit,proto3" json:"limit,omitempty"`
	Offset        int32 `protobuf:"varint,2,opt,name=offset,proto3" json:"offset,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *ListMyBookingsRequest) Reset() {
	*x = ListMyBookingsRequest{}
	mi := &file_nii_results_v1_results_proto_msgTypes[9]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *ListMyBookingsRequest) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*ListMyBookingsRequest) ProtoMessage() {}

func (x *ListMyBookingsRequest) ProtoReflect() protoreflect.Message {
	mi := &file_nii_results_v1_results_proto_msgTypes[9]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*ListMyBookingsRequest) Descriptor() ([]byte, []int) {
	return file_nii_results_v1_results_proto_rawDescGZIP(), []int{9}
}

func (x *ListMyBookingsRequest) GetLimit() int32 {
	if x != nil {
		return x.Limit
	}
	return 0
}

func (x *ListMyBookingsRequest) GetOffset() int32 {
	if x != nil {
		return x.Offset
	}
	return 0
}

type ListBookingsResponse struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	Bookings      []*Booking             `protobuf:"bytes,1,rep,name=bookings,proto3" json:"bookings,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *ListBookingsResponse) Reset() {
	*x = ListBookingsResponse{}
	mi := &file_nii_results_v1_results_proto_msgTypes[10]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *ListBookingsResponse) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*ListBookingsResponse) ProtoMessage() {}

func (x *ListBookingsResponse) ProtoReflect() protoreflect.Message {
	mi := &file_nii_results_v1_results_proto_msgTypes[10]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*ListBookingsResponse) Descriptor() ([]byte, []int) {
	return file_nii_results_v1_results_proto_rawDescGZIP(), []int{10}
}

func (x *ListBookingsResponse) GetBookings() []*Booking {
	if x != nil {
		return x.Bookings
	}
	return nil
}

type GetBookingRequest struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	BookingId     string                 `protobuf:"bytes,1,opt,name=booking_id,json=bookingId,proto3" json:"booking_id,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *GetBookingRequest) Reset() {
	*x = GetBookingRequest{}
	mi := &file_nii_results_v1_results_proto_msgTypes[11]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *GetBookingRequest) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*GetBookingRequest) ProtoMessage() {}

func (x *GetBookingRequest) ProtoReflect() protoreflect.Message {
	mi := &file_nii_results_v1_results_proto_msgTypes[11]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*GetBookingRequest) Descriptor() ([]byte, []int) {
	return file_nii_results_v1_results_proto_rawDescGZIP(), []int{11}
}

func (x *GetBookingRequest) GetBookingId() string {
	if x != nil {
		return x.BookingId
	}
	return ""
}

type CancelBookingRequest struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	BookingId     string                 `protobuf:"bytes,1,opt,name=booking_id,json=bookingId,proto3" json:"booking_id,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *CancelBookingRequest) Reset() {
	*x = CancelBookingRequest{}
	mi := &file_nii_results_v1_results_proto_msgTypes[12]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *CancelBookingRequest) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*CancelBookingRequest) ProtoMessage() {}

func (x *CancelBookingRequest) ProtoReflect() protoreflect.Message {
	mi := &file_nii_results_v1_results_proto_msgTypes[12]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*CancelBookingRequest) Descriptor() ([]byte, []int) {
	return file_nii_results_v1_results_proto_rawDescGZIP(), []int{12}
}

func (x *CancelBookingRequest) GetBookingId() string {
	if x != nil {
		return x.BookingId
	}
	return ""
}

type CreateLabRequest struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	Lab           *Lab                   `protobuf:"bytes,1,opt,name=lab,proto3" json:"lab,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *CreateLabRequest) Reset() {
	*x = CreateLabRequest{}
	mi := &file_nii_results_v1_results_proto_msgTypes[13]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *CreateLabRequest) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*CreateLabRequest) ProtoMessage() {}

func (x *CreateLabRequest) ProtoReflect() protoreflect.Message {
	mi := &file_nii_results_v1_results_proto_msgTypes[13]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*CreateLabRequest) Descriptor() ([]byte, []int) {
	return file_nii_results_v1_results_proto_rawDescGZIP(), []int{13}
}

func (x *CreateLabRequest) GetLab() *Lab {
	if x != nil {
		return x.Lab
	}
	return nil
}

type ListAllBookingsRequest struct {
	state protoimpl.MessageState `protogen:"open.v1"`

	LabId         string `protobuf:"bytes,1,opt,name=lab_id,json=labId,proto3" json:"lab_id,omitempty"`
	Limit         int32  `protobuf:"varint,2,opt,name=limit,proto3" json:"limit,omitempty"`
	Offset        int32  `protobuf:"varint,3,opt,name=offset,proto3" json:"offset,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *ListAllBookingsRequest) Reset() {
	*x = ListAllBookingsRequest{}
	mi := &file_nii_results_v1_results_proto_msgTypes[14]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *ListAllBookingsRequest) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*ListAllBookingsRequest) ProtoMessage() {}

func (x *ListAllBookingsRequest) ProtoReflect() protoreflect.Message {
	mi := &file_nii_results_v1_results_proto_msgTypes[14]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*ListAllBookingsRequest) Descriptor() ([]byte, []int) {
	return file_nii_results_v1_results_proto_rawDescGZIP(), []int{14}
}

func (x *ListAllBookingsRequest) GetLabId() string {
	if x != nil {
		return x.LabId
	}
	return ""
}

func (x *ListAllBookingsRequest) GetLimit() int32 {
	if x != nil {
		return x.Limit
	}
	return 0
}

func (x *ListAllBookingsRequest) GetOffset() int32 {
	if x != nil {
		return x.Offset
	}
	return 0
}

type Measurement struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	Name          string                 `protobuf:"bytes,1,opt,name=name,proto3" json:"name,omitempty"`
	Value         float64                `protobuf:"fixed64,2,opt,name=value,proto3" json:"value,omitempty"`
	Unit          string                 `protobuf:"bytes,3,opt,name=unit,proto3" json:"unit,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *Measurement) Reset() {
	*x = Measurement{}
	mi := &file_nii_results_v1_results_proto_msgTypes[15]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *Measurement) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*Measurement) ProtoMessage() {}

func (x *Measurement) ProtoReflect() protoreflect.Message {
	mi := &file_nii_results_v1_results_proto_msgTypes[15]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*Measurement) Descriptor() ([]byte, []int) {
	return file_nii_results_v1_results_proto_rawDescGZIP(), []int{15}
}

func (x *Measurement) GetName() string {
	if x != nil {
		return x.Name
	}
	return ""
}

func (x *Measurement) GetValue() float64 {
	if x != nil {
		return x.Value
	}
	return 0
}

func (x *Measurement) GetUnit() string {
	if x != nil {
		return x.Unit
	}
	return ""
}

type Experiment struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	Id            string                 `protobuf:"bytes,1,opt,name=id,proto3" json:"id,omitempty"`
	OwnerId       string                 `protobuf:"bytes,2,opt,name=owner_id,json=ownerId,proto3" json:"owner_id,omitempty"`
	OwnerUsername string                 `protobuf:"bytes,3,opt,name=owner_username,json=ownerUsername,proto3" json:"owner_username,omitempty"`
	Title         string                 `protobuf:"bytes,4,opt,name=title,proto3" json:"title,omitempty"`
	LabId         string                 `protobuf:"bytes,5,opt,name=lab_id,json=labId,proto3" json:"lab_id,omitempty"`
	Status        ExperimentStatus       `protobuf:"varint,6,opt,name=status,proto3,enum=nii.results.v1.ExperimentStatus" json:"status,omitempty"`
	Visibility    Visibility             `protobuf:"varint,7,opt,name=visibility,proto3,enum=nii.results.v1.Visibility" json:"visibility,omitempty"`
	Tags          []string               `protobuf:"bytes,8,rep,name=tags,proto3" json:"tags,omitempty"`
	SampleCount   int32                  `protobuf:"varint,9,opt,name=sample_count,json=sampleCount,proto3" json:"sample_count,omitempty"`
	Summary       string                 `protobuf:"bytes,10,opt,name=summary,proto3" json:"summary,omitempty"`
	Measurements  []*Measurement         `protobuf:"bytes,11,rep,name=measurements,proto3" json:"measurements,omitempty"`

	Notes string `protobuf:"bytes,12,opt,name=notes,proto3" json:"notes,omitempty"`

	CreatedAt string `protobuf:"bytes,13,opt,name=created_at,json=createdAt,proto3" json:"created_at,omitempty"`
	UpdatedAt string `protobuf:"bytes,14,opt,name=updated_at,json=updatedAt,proto3" json:"updated_at,omitempty"`

	LabName       string `protobuf:"bytes,15,opt,name=lab_name,json=labName,proto3" json:"lab_name,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *Experiment) Reset() {
	*x = Experiment{}
	mi := &file_nii_results_v1_results_proto_msgTypes[16]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *Experiment) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*Experiment) ProtoMessage() {}

func (x *Experiment) ProtoReflect() protoreflect.Message {
	mi := &file_nii_results_v1_results_proto_msgTypes[16]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*Experiment) Descriptor() ([]byte, []int) {
	return file_nii_results_v1_results_proto_rawDescGZIP(), []int{16}
}

func (x *Experiment) GetId() string {
	if x != nil {
		return x.Id
	}
	return ""
}

func (x *Experiment) GetOwnerId() string {
	if x != nil {
		return x.OwnerId
	}
	return ""
}

func (x *Experiment) GetOwnerUsername() string {
	if x != nil {
		return x.OwnerUsername
	}
	return ""
}

func (x *Experiment) GetTitle() string {
	if x != nil {
		return x.Title
	}
	return ""
}

func (x *Experiment) GetLabId() string {
	if x != nil {
		return x.LabId
	}
	return ""
}

func (x *Experiment) GetStatus() ExperimentStatus {
	if x != nil {
		return x.Status
	}
	return ExperimentStatus_EXPERIMENT_STATUS_UNSPECIFIED
}

func (x *Experiment) GetVisibility() Visibility {
	if x != nil {
		return x.Visibility
	}
	return Visibility_VISIBILITY_UNSPECIFIED
}

func (x *Experiment) GetTags() []string {
	if x != nil {
		return x.Tags
	}
	return nil
}

func (x *Experiment) GetSampleCount() int32 {
	if x != nil {
		return x.SampleCount
	}
	return 0
}

func (x *Experiment) GetSummary() string {
	if x != nil {
		return x.Summary
	}
	return ""
}

func (x *Experiment) GetMeasurements() []*Measurement {
	if x != nil {
		return x.Measurements
	}
	return nil
}

func (x *Experiment) GetNotes() string {
	if x != nil {
		return x.Notes
	}
	return ""
}

func (x *Experiment) GetCreatedAt() string {
	if x != nil {
		return x.CreatedAt
	}
	return ""
}

func (x *Experiment) GetUpdatedAt() string {
	if x != nil {
		return x.UpdatedAt
	}
	return ""
}

func (x *Experiment) GetLabName() string {
	if x != nil {
		return x.LabName
	}
	return ""
}

type CreateExperimentRequest struct {
	state protoimpl.MessageState `protogen:"open.v1"`

	Title string `protobuf:"bytes,1,opt,name=title,proto3" json:"title,omitempty"`
	LabId string `protobuf:"bytes,2,opt,name=lab_id,json=labId,proto3" json:"lab_id,omitempty"`

	Visibility Visibility `protobuf:"varint,3,opt,name=visibility,proto3,enum=nii.results.v1.Visibility" json:"visibility,omitempty"`

	Tags        []string `protobuf:"bytes,4,rep,name=tags,proto3" json:"tags,omitempty"`
	SampleCount int32    `protobuf:"varint,5,opt,name=sample_count,json=sampleCount,proto3" json:"sample_count,omitempty"`

	Summary string `protobuf:"bytes,6,opt,name=summary,proto3" json:"summary,omitempty"`

	Notes string `protobuf:"bytes,7,opt,name=notes,proto3" json:"notes,omitempty"`

	IdempotencyKey string `protobuf:"bytes,8,opt,name=idempotency_key,json=idempotencyKey,proto3" json:"idempotency_key,omitempty"`
	unknownFields  protoimpl.UnknownFields
	sizeCache      protoimpl.SizeCache
}

func (x *CreateExperimentRequest) Reset() {
	*x = CreateExperimentRequest{}
	mi := &file_nii_results_v1_results_proto_msgTypes[17]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *CreateExperimentRequest) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*CreateExperimentRequest) ProtoMessage() {}

func (x *CreateExperimentRequest) ProtoReflect() protoreflect.Message {
	mi := &file_nii_results_v1_results_proto_msgTypes[17]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*CreateExperimentRequest) Descriptor() ([]byte, []int) {
	return file_nii_results_v1_results_proto_rawDescGZIP(), []int{17}
}

func (x *CreateExperimentRequest) GetTitle() string {
	if x != nil {
		return x.Title
	}
	return ""
}

func (x *CreateExperimentRequest) GetLabId() string {
	if x != nil {
		return x.LabId
	}
	return ""
}

func (x *CreateExperimentRequest) GetVisibility() Visibility {
	if x != nil {
		return x.Visibility
	}
	return Visibility_VISIBILITY_UNSPECIFIED
}

func (x *CreateExperimentRequest) GetTags() []string {
	if x != nil {
		return x.Tags
	}
	return nil
}

func (x *CreateExperimentRequest) GetSampleCount() int32 {
	if x != nil {
		return x.SampleCount
	}
	return 0
}

func (x *CreateExperimentRequest) GetSummary() string {
	if x != nil {
		return x.Summary
	}
	return ""
}

func (x *CreateExperimentRequest) GetNotes() string {
	if x != nil {
		return x.Notes
	}
	return ""
}

func (x *CreateExperimentRequest) GetIdempotencyKey() string {
	if x != nil {
		return x.IdempotencyKey
	}
	return ""
}

type GetExperimentRequest struct {
	state        protoimpl.MessageState `protogen:"open.v1"`
	ExperimentId string                 `protobuf:"bytes,1,opt,name=experiment_id,json=experimentId,proto3" json:"experiment_id,omitempty"`

	IdempotencyKey string `protobuf:"bytes,2,opt,name=idempotency_key,json=idempotencyKey,proto3" json:"idempotency_key,omitempty"`
	unknownFields  protoimpl.UnknownFields
	sizeCache      protoimpl.SizeCache
}

func (x *GetExperimentRequest) Reset() {
	*x = GetExperimentRequest{}
	mi := &file_nii_results_v1_results_proto_msgTypes[18]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *GetExperimentRequest) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*GetExperimentRequest) ProtoMessage() {}

func (x *GetExperimentRequest) ProtoReflect() protoreflect.Message {
	mi := &file_nii_results_v1_results_proto_msgTypes[18]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*GetExperimentRequest) Descriptor() ([]byte, []int) {
	return file_nii_results_v1_results_proto_rawDescGZIP(), []int{18}
}

func (x *GetExperimentRequest) GetExperimentId() string {
	if x != nil {
		return x.ExperimentId
	}
	return ""
}

func (x *GetExperimentRequest) GetIdempotencyKey() string {
	if x != nil {
		return x.IdempotencyKey
	}
	return ""
}

type UpdateExperimentRequest struct {
	state        protoimpl.MessageState `protogen:"open.v1"`
	ExperimentId string                 `protobuf:"bytes,1,opt,name=experiment_id,json=experimentId,proto3" json:"experiment_id,omitempty"`

	Status ExperimentStatus `protobuf:"varint,2,opt,name=status,proto3,enum=nii.results.v1.ExperimentStatus" json:"status,omitempty"`

	Summary string `protobuf:"bytes,3,opt,name=summary,proto3" json:"summary,omitempty"`

	AddMeasurements []*Measurement `protobuf:"bytes,4,rep,name=add_measurements,json=addMeasurements,proto3" json:"add_measurements,omitempty"`
	unknownFields   protoimpl.UnknownFields
	sizeCache       protoimpl.SizeCache
}

func (x *UpdateExperimentRequest) Reset() {
	*x = UpdateExperimentRequest{}
	mi := &file_nii_results_v1_results_proto_msgTypes[19]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *UpdateExperimentRequest) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*UpdateExperimentRequest) ProtoMessage() {}

func (x *UpdateExperimentRequest) ProtoReflect() protoreflect.Message {
	mi := &file_nii_results_v1_results_proto_msgTypes[19]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*UpdateExperimentRequest) Descriptor() ([]byte, []int) {
	return file_nii_results_v1_results_proto_rawDescGZIP(), []int{19}
}

func (x *UpdateExperimentRequest) GetExperimentId() string {
	if x != nil {
		return x.ExperimentId
	}
	return ""
}

func (x *UpdateExperimentRequest) GetStatus() ExperimentStatus {
	if x != nil {
		return x.Status
	}
	return ExperimentStatus_EXPERIMENT_STATUS_UNSPECIFIED
}

func (x *UpdateExperimentRequest) GetSummary() string {
	if x != nil {
		return x.Summary
	}
	return ""
}

func (x *UpdateExperimentRequest) GetAddMeasurements() []*Measurement {
	if x != nil {
		return x.AddMeasurements
	}
	return nil
}

type ListMyExperimentsRequest struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	Limit         int32                  `protobuf:"varint,1,opt,name=limit,proto3" json:"limit,omitempty"`
	Offset        int32                  `protobuf:"varint,2,opt,name=offset,proto3" json:"offset,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *ListMyExperimentsRequest) Reset() {
	*x = ListMyExperimentsRequest{}
	mi := &file_nii_results_v1_results_proto_msgTypes[20]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *ListMyExperimentsRequest) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*ListMyExperimentsRequest) ProtoMessage() {}

func (x *ListMyExperimentsRequest) ProtoReflect() protoreflect.Message {
	mi := &file_nii_results_v1_results_proto_msgTypes[20]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*ListMyExperimentsRequest) Descriptor() ([]byte, []int) {
	return file_nii_results_v1_results_proto_rawDescGZIP(), []int{20}
}

func (x *ListMyExperimentsRequest) GetLimit() int32 {
	if x != nil {
		return x.Limit
	}
	return 0
}

func (x *ListMyExperimentsRequest) GetOffset() int32 {
	if x != nil {
		return x.Offset
	}
	return 0
}

type SearchExperimentsRequest struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	Filter        *structpb.Struct       `protobuf:"bytes,1,opt,name=filter,proto3" json:"filter,omitempty"`
	Limit         int32                  `protobuf:"varint,2,opt,name=limit,proto3" json:"limit,omitempty"`
	Offset        int32                  `protobuf:"varint,3,opt,name=offset,proto3" json:"offset,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *SearchExperimentsRequest) Reset() {
	*x = SearchExperimentsRequest{}
	mi := &file_nii_results_v1_results_proto_msgTypes[21]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *SearchExperimentsRequest) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*SearchExperimentsRequest) ProtoMessage() {}

func (x *SearchExperimentsRequest) ProtoReflect() protoreflect.Message {
	mi := &file_nii_results_v1_results_proto_msgTypes[21]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*SearchExperimentsRequest) Descriptor() ([]byte, []int) {
	return file_nii_results_v1_results_proto_rawDescGZIP(), []int{21}
}

func (x *SearchExperimentsRequest) GetFilter() *structpb.Struct {
	if x != nil {
		return x.Filter
	}
	return nil
}

func (x *SearchExperimentsRequest) GetLimit() int32 {
	if x != nil {
		return x.Limit
	}
	return 0
}

func (x *SearchExperimentsRequest) GetOffset() int32 {
	if x != nil {
		return x.Offset
	}
	return 0
}

type ListExperimentsResponse struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	Experiments   []*Experiment          `protobuf:"bytes,1,rep,name=experiments,proto3" json:"experiments,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *ListExperimentsResponse) Reset() {
	*x = ListExperimentsResponse{}
	mi := &file_nii_results_v1_results_proto_msgTypes[22]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *ListExperimentsResponse) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*ListExperimentsResponse) ProtoMessage() {}

func (x *ListExperimentsResponse) ProtoReflect() protoreflect.Message {
	mi := &file_nii_results_v1_results_proto_msgTypes[22]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*ListExperimentsResponse) Descriptor() ([]byte, []int) {
	return file_nii_results_v1_results_proto_rawDescGZIP(), []int{22}
}

func (x *ListExperimentsResponse) GetExperiments() []*Experiment {
	if x != nil {
		return x.Experiments
	}
	return nil
}

var File_nii_results_v1_results_proto protoreflect.FileDescriptor

const file_nii_results_v1_results_proto_rawDesc = "" +
	"\n" +
	"\x1cnii/results/v1/results.proto\x12\x0enii.results.v1\x1a\x1cgoogle/api/annotations.proto\x1a\x1cgoogle/protobuf/struct.proto\x1a.protoc-gen-openapiv2/options/annotations.proto\"\xa1\x01\n" +
	"\x03Lab\x12\x0e\n" +
	"\x02id\x18\x01 \x01(\tR\x02id\x12\x12\n" +
	"\x04name\x18\x02 \x01(\tR\x04name\x12\x1a\n" +
	"\bbuilding\x18\x03 \x01(\tR\bbuilding\x12\x1a\n" +
	"\bcapacity\x18\x04 \x01(\x05R\bcapacity\x12\x1c\n" +
	"\tequipment\x18\x05 \x03(\tR\tequipment\x12 \n" +
	"\vdescription\x18\x06 \x01(\tR\vdescription\"\xd8\x02\n" +
	"\aBooking\x12\x0e\n" +
	"\x02id\x18\x01 \x01(\tR\x02id\x12\x15\n" +
	"\x06lab_id\x18\x02 \x01(\tR\x05labId\x12\x19\n" +
	"\bowner_id\x18\x03 \x01(\tR\aownerId\x12%\n" +
	"\x0eowner_username\x18\x04 \x01(\tR\rownerUsername\x12\x1d\n" +
	"\n" +
	"start_time\x18\x05 \x01(\tR\tstartTime\x12\x19\n" +
	"\bend_time\x18\x06 \x01(\tR\aendTime\x12\x18\n" +
	"\apurpose\x18\a \x01(\tR\apurpose\x12\x1f\n" +
	"\vaccess_note\x18\b \x01(\tR\n" +
	"accessNote\x125\n" +
	"\x06status\x18\t \x01(\x0e2\x1d.nii.results.v1.BookingStatusR\x06status\x12\x1d\n" +
	"\n" +
	"created_at\x18\n" +
	" \x01(\tR\tcreatedAt\x12\x19\n" +
	"\blab_name\x18\v \x01(\tR\alabName\"X\n" +
	"\bBusySlot\x12\x1d\n" +
	"\n" +
	"start_time\x18\x01 \x01(\tR\tstartTime\x12\x19\n" +
	"\bend_time\x18\x02 \x01(\tR\aendTime\x12\x12\n" +
	"\x04mine\x18\x03 \x01(\bR\x04mine\"\x11\n" +
	"\x0fListLabsRequest\";\n" +
	"\x10ListLabsResponse\x12'\n" +
	"\x04labs\x18\x01 \x03(\v2\x13.nii.results.v1.LabR\x04labs\"&\n" +
	"\rGetLabRequest\x12\x15\n" +
	"\x06lab_id\x18\x01 \x01(\tR\x05labId\"R\n" +
	"\x15GetLabScheduleRequest\x12\x15\n" +
	"\x06lab_id\x18\x01 \x01(\tR\x05labId\x12\x12\n" +
	"\x04from\x18\x02 \x01(\tR\x04from\x12\x0e\n" +
	"\x02to\x18\x03 \x01(\tR\x02to\"]\n" +
	"\x16GetLabScheduleResponse\x12\x15\n" +
	"\x06lab_id\x18\x01 \x01(\tR\x05labId\x12,\n" +
	"\x04busy\x18\x02 \x03(\v2\x18.nii.results.v1.BusySlotR\x04busy\"\xa2\x01\n" +
	"\x14CreateBookingRequest\x12\x15\n" +
	"\x06lab_id\x18\x01 \x01(\tR\x05labId\x12\x1d\n" +
	"\n" +
	"start_time\x18\x02 \x01(\tR\tstartTime\x12\x19\n" +
	"\bend_time\x18\x03 \x01(\tR\aendTime\x12\x18\n" +
	"\apurpose\x18\x04 \x01(\tR\apurpose\x12\x1f\n" +
	"\vaccess_note\x18\x05 \x01(\tR\n" +
	"accessNote\"E\n" +
	"\x15ListMyBookingsRequest\x12\x14\n" +
	"\x05limit\x18\x01 \x01(\x05R\x05limit\x12\x16\n" +
	"\x06offset\x18\x02 \x01(\x05R\x06offset\"K\n" +
	"\x14ListBookingsResponse\x123\n" +
	"\bbookings\x18\x01 \x03(\v2\x17.nii.results.v1.BookingR\bbookings\"2\n" +
	"\x11GetBookingRequest\x12\x1d\n" +
	"\n" +
	"booking_id\x18\x01 \x01(\tR\tbookingId\"5\n" +
	"\x14CancelBookingRequest\x12\x1d\n" +
	"\n" +
	"booking_id\x18\x01 \x01(\tR\tbookingId\"9\n" +
	"\x10CreateLabRequest\x12%\n" +
	"\x03lab\x18\x01 \x01(\v2\x13.nii.results.v1.LabR\x03lab\"]\n" +
	"\x16ListAllBookingsRequest\x12\x15\n" +
	"\x06lab_id\x18\x01 \x01(\tR\x05labId\x12\x14\n" +
	"\x05limit\x18\x02 \x01(\x05R\x05limit\x12\x16\n" +
	"\x06offset\x18\x03 \x01(\x05R\x06offset\"K\n" +
	"\vMeasurement\x12\x12\n" +
	"\x04name\x18\x01 \x01(\tR\x04name\x12\x14\n" +
	"\x05value\x18\x02 \x01(\x01R\x05value\x12\x12\n" +
	"\x04unit\x18\x03 \x01(\tR\x04unit\"\x82\x04\n" +
	"\n" +
	"Experiment\x12\x0e\n" +
	"\x02id\x18\x01 \x01(\tR\x02id\x12\x19\n" +
	"\bowner_id\x18\x02 \x01(\tR\aownerId\x12%\n" +
	"\x0eowner_username\x18\x03 \x01(\tR\rownerUsername\x12\x14\n" +
	"\x05title\x18\x04 \x01(\tR\x05title\x12\x15\n" +
	"\x06lab_id\x18\x05 \x01(\tR\x05labId\x128\n" +
	"\x06status\x18\x06 \x01(\x0e2 .nii.results.v1.ExperimentStatusR\x06status\x12:\n" +
	"\n" +
	"visibility\x18\a \x01(\x0e2\x1a.nii.results.v1.VisibilityR\n" +
	"visibility\x12\x12\n" +
	"\x04tags\x18\b \x03(\tR\x04tags\x12!\n" +
	"\fsample_count\x18\t \x01(\x05R\vsampleCount\x12\x18\n" +
	"\asummary\x18\n" +
	" \x01(\tR\asummary\x12?\n" +
	"\fmeasurements\x18\v \x03(\v2\x1b.nii.results.v1.MeasurementR\fmeasurements\x12\x14\n" +
	"\x05notes\x18\f \x01(\tR\x05notes\x12\x1d\n" +
	"\n" +
	"created_at\x18\r \x01(\tR\tcreatedAt\x12\x1d\n" +
	"\n" +
	"updated_at\x18\x0e \x01(\tR\tupdatedAt\x12\x19\n" +
	"\blab_name\x18\x0f \x01(\tR\alabName\"\x92\x02\n" +
	"\x17CreateExperimentRequest\x12\x14\n" +
	"\x05title\x18\x01 \x01(\tR\x05title\x12\x15\n" +
	"\x06lab_id\x18\x02 \x01(\tR\x05labId\x12:\n" +
	"\n" +
	"visibility\x18\x03 \x01(\x0e2\x1a.nii.results.v1.VisibilityR\n" +
	"visibility\x12\x12\n" +
	"\x04tags\x18\x04 \x03(\tR\x04tags\x12!\n" +
	"\fsample_count\x18\x05 \x01(\x05R\vsampleCount\x12\x18\n" +
	"\asummary\x18\x06 \x01(\tR\asummary\x12\x14\n" +
	"\x05notes\x18\a \x01(\tR\x05notes\x12'\n" +
	"\x0fidempotency_key\x18\b \x01(\tR\x0eidempotencyKey\"d\n" +
	"\x14GetExperimentRequest\x12#\n" +
	"\rexperiment_id\x18\x01 \x01(\tR\fexperimentId\x12'\n" +
	"\x0fidempotency_key\x18\x02 \x01(\tR\x0eidempotencyKey\"\xda\x01\n" +
	"\x17UpdateExperimentRequest\x12#\n" +
	"\rexperiment_id\x18\x01 \x01(\tR\fexperimentId\x128\n" +
	"\x06status\x18\x02 \x01(\x0e2 .nii.results.v1.ExperimentStatusR\x06status\x12\x18\n" +
	"\asummary\x18\x03 \x01(\tR\asummary\x12F\n" +
	"\x10add_measurements\x18\x04 \x03(\v2\x1b.nii.results.v1.MeasurementR\x0faddMeasurements\"H\n" +
	"\x18ListMyExperimentsRequest\x12\x14\n" +
	"\x05limit\x18\x01 \x01(\x05R\x05limit\x12\x16\n" +
	"\x06offset\x18\x02 \x01(\x05R\x06offset\"y\n" +
	"\x18SearchExperimentsRequest\x12/\n" +
	"\x06filter\x18\x01 \x01(\v2\x17.google.protobuf.StructR\x06filter\x12\x14\n" +
	"\x05limit\x18\x02 \x01(\x05R\x05limit\x12\x16\n" +
	"\x06offset\x18\x03 \x01(\x05R\x06offset\"W\n" +
	"\x17ListExperimentsResponse\x12<\n" +
	"\vexperiments\x18\x01 \x03(\v2\x1a.nii.results.v1.ExperimentR\vexperiments*h\n" +
	"\rBookingStatus\x12\x1e\n" +
	"\x1aBOOKING_STATUS_UNSPECIFIED\x10\x00\x12\x19\n" +
	"\x15BOOKING_STATUS_ACTIVE\x10\x01\x12\x1c\n" +
	"\x18BOOKING_STATUS_CANCELLED\x10\x02*\xb2\x01\n" +
	"\x10ExperimentStatus\x12!\n" +
	"\x1dEXPERIMENT_STATUS_UNSPECIFIED\x10\x00\x12\x1d\n" +
	"\x19EXPERIMENT_STATUS_PLANNED\x10\x01\x12\x1d\n" +
	"\x19EXPERIMENT_STATUS_RUNNING\x10\x02\x12\x1f\n" +
	"\x1bEXPERIMENT_STATUS_COMPLETED\x10\x03\x12\x1c\n" +
	"\x18EXPERIMENT_STATUS_FAILED\x10\x04*W\n" +
	"\n" +
	"Visibility\x12\x1a\n" +
	"\x16VISIBILITY_UNSPECIFIED\x10\x00\x12\x15\n" +
	"\x11VISIBILITY_PUBLIC\x10\x01\x12\x16\n" +
	"\x12VISIBILITY_PRIVATE\x10\x022\xdb\b\n" +
	"\n" +
	"LabService\x12h\n" +
	"\bListLabs\x12\x1f.nii.results.v1.ListLabsRequest\x1a .nii.results.v1.ListLabsResponse\"\x19\x92A\x02b\x00\x82\xd3\xe4\x93\x02\x0e\x12\f/api/v1/labs\x12`\n" +
	"\x06GetLab\x12\x1d.nii.results.v1.GetLabRequest\x1a\x13.nii.results.v1.Lab\"\"\x92A\x02b\x00\x82\xd3\xe4\x93\x02\x17\x12\x15/api/v1/labs/{lab_id}\x12\xa8\x03\n" +
	"\x0eGetLabSchedule\x12%.nii.results.v1.GetLabScheduleRequest\x1a&.nii.results.v1.GetLabScheduleResponse\"\xc6\x02\x92A\x9c\x02\x1a\x89\x02Публичный. Без токена работает анонимно. Если передать Authorization: Bearer <token>, то у интервалов текущего пользователя mine=true (для подсветки своих броней).b\x00b\f\n" +
	"\n" +
	"\n" +
	"\x06Bearer\x12\x00\x82\xd3\xe4\x93\x02 \x12\x1e/api/v1/labs/{lab_id}/schedule\x12k\n" +
	"\rCreateBooking\x12$.nii.results.v1.CreateBookingRequest\x1a\x17.nii.results.v1.Booking\"\x1b\x82\xd3\xe4\x93\x02\x15:\x01*\"\x10/api/v1/bookings\x12w\n" +
	"\x0eListMyBookings\x12%.nii.results.v1.ListMyBookingsRequest\x1a$.nii.results.v1.ListBookingsResponse\"\x18\x82\xd3\xe4\x93\x02\x12\x12\x10/api/v1/bookings\x12o\n" +
	"\n" +
	"GetBooking\x12!.nii.results.v1.GetBookingRequest\x1a\x17.nii.results.v1.Booking\"%\x82\xd3\xe4\x93\x02\x1f\x12\x1d/api/v1/bookings/{booking_id}\x12\x7f\n" +
	"\rCancelBooking\x12$.nii.results.v1.CancelBookingRequest\x1a\x17.nii.results.v1.Booking\"/\x82\xd3\xe4\x93\x02):\x01*\"$/api/v1/bookings/{booking_id}:cancel2\xf7\x01\n" +
	"\x0fLabAdminService\x12c\n" +
	"\tCreateLab\x12 .nii.results.v1.CreateLabRequest\x1a\x13.nii.results.v1.Lab\"\x1f\x82\xd3\xe4\x93\x02\x19:\x03lab\"\x12/api/v1/admin/labs\x12\x7f\n" +
	"\x0fListAllBookings\x12&.nii.results.v1.ListAllBookingsRequest\x1a$.nii.results.v1.ListBookingsResponse\"\x1e\x82\xd3\xe4\x93\x02\x18\x12\x16/api/v1/admin/bookings2\xac\x05\n" +
	"\x11ExperimentService\x12w\n" +
	"\x10CreateExperiment\x12'.nii.results.v1.CreateExperimentRequest\x1a\x1a.nii.results.v1.Experiment\"\x1e\x82\xd3\xe4\x93\x02\x18:\x01*\"\x13/api/v1/experiments\x12~\n" +
	"\rGetExperiment\x12$.nii.results.v1.GetExperimentRequest\x1a\x1a.nii.results.v1.Experiment\"+\x82\xd3\xe4\x93\x02%\x12#/api/v1/experiments/{experiment_id}\x12\x87\x01\n" +
	"\x10UpdateExperiment\x12'.nii.results.v1.UpdateExperimentRequest\x1a\x1a.nii.results.v1.Experiment\".\x82\xd3\xe4\x93\x02(:\x01*2#/api/v1/experiments/{experiment_id}\x12\x83\x01\n" +
	"\x11ListMyExperiments\x12(.nii.results.v1.ListMyExperimentsRequest\x1a'.nii.results.v1.ListExperimentsResponse\"\x1b\x82\xd3\xe4\x93\x02\x15\x12\x13/api/v1/experiments\x12\x8d\x01\n" +
	"\x11SearchExperiments\x12(.nii.results.v1.SearchExperimentsRequest\x1a'.nii.results.v1.ListExperimentsResponse\"%\x82\xd3\xe4\x93\x02\x1f:\x01*\"\x1a/api/v1/experiments:searchB,Z*nii-portal/gen/go/nii/results/v1;resultsv1b\x06proto3"

var (
	file_nii_results_v1_results_proto_rawDescOnce sync.Once
	file_nii_results_v1_results_proto_rawDescData []byte
)

func file_nii_results_v1_results_proto_rawDescGZIP() []byte {
	file_nii_results_v1_results_proto_rawDescOnce.Do(func() {
		file_nii_results_v1_results_proto_rawDescData = protoimpl.X.CompressGZIP(unsafe.Slice(unsafe.StringData(file_nii_results_v1_results_proto_rawDesc), len(file_nii_results_v1_results_proto_rawDesc)))
	})
	return file_nii_results_v1_results_proto_rawDescData
}

var file_nii_results_v1_results_proto_enumTypes = make([]protoimpl.EnumInfo, 3)
var file_nii_results_v1_results_proto_msgTypes = make([]protoimpl.MessageInfo, 23)
var file_nii_results_v1_results_proto_goTypes = []any{
	(BookingStatus)(0),
	(ExperimentStatus)(0),
	(Visibility)(0),
	(*Lab)(nil),
	(*Booking)(nil),
	(*BusySlot)(nil),
	(*ListLabsRequest)(nil),
	(*ListLabsResponse)(nil),
	(*GetLabRequest)(nil),
	(*GetLabScheduleRequest)(nil),
	(*GetLabScheduleResponse)(nil),
	(*CreateBookingRequest)(nil),
	(*ListMyBookingsRequest)(nil),
	(*ListBookingsResponse)(nil),
	(*GetBookingRequest)(nil),
	(*CancelBookingRequest)(nil),
	(*CreateLabRequest)(nil),
	(*ListAllBookingsRequest)(nil),
	(*Measurement)(nil),
	(*Experiment)(nil),
	(*CreateExperimentRequest)(nil),
	(*GetExperimentRequest)(nil),
	(*UpdateExperimentRequest)(nil),
	(*ListMyExperimentsRequest)(nil),
	(*SearchExperimentsRequest)(nil),
	(*ListExperimentsResponse)(nil),
	(*structpb.Struct)(nil),
}
var file_nii_results_v1_results_proto_depIdxs = []int32{
	0,
	3,
	5,
	4,
	3,
	1,
	2,
	18,
	2,
	1,
	18,
	26,
	19,
	6,
	8,
	9,
	11,
	12,
	14,
	15,
	16,
	17,
	20,
	21,
	22,
	23,
	24,
	7,
	3,
	10,
	4,
	13,
	4,
	4,
	3,
	13,
	19,
	19,
	19,
	25,
	25,
	27,
	13,
	13,
	13,
	0,
}

func init() { file_nii_results_v1_results_proto_init() }
func file_nii_results_v1_results_proto_init() {
	if File_nii_results_v1_results_proto != nil {
		return
	}
	type x struct{}
	out := protoimpl.TypeBuilder{
		File: protoimpl.DescBuilder{
			GoPackagePath: reflect.TypeOf(x{}).PkgPath(),
			RawDescriptor: unsafe.Slice(unsafe.StringData(file_nii_results_v1_results_proto_rawDesc), len(file_nii_results_v1_results_proto_rawDesc)),
			NumEnums:      3,
			NumMessages:   23,
			NumExtensions: 0,
			NumServices:   3,
		},
		GoTypes:           file_nii_results_v1_results_proto_goTypes,
		DependencyIndexes: file_nii_results_v1_results_proto_depIdxs,
		EnumInfos:         file_nii_results_v1_results_proto_enumTypes,
		MessageInfos:      file_nii_results_v1_results_proto_msgTypes,
	}.Build()
	File_nii_results_v1_results_proto = out.File
	file_nii_results_v1_results_proto_goTypes = nil
	file_nii_results_v1_results_proto_depIdxs = nil
}
