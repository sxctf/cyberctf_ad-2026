package notificationsv1

import (
	_ "google.golang.org/genproto/googleapis/api/annotations"
	protoreflect "google.golang.org/protobuf/reflect/protoreflect"
	protoimpl "google.golang.org/protobuf/runtime/protoimpl"
	reflect "reflect"
	sync "sync"
	unsafe "unsafe"
)

const (
	_ = protoimpl.EnforceVersion(20 - protoimpl.MinVersion)

	_ = protoimpl.EnforceVersion(protoimpl.MaxVersion - 20)
)

type NotificationKind int32

const (
	NotificationKind_NOTIFICATION_KIND_UNSPECIFIED NotificationKind = 0
	NotificationKind_NOTIFICATION_KIND_SYSTEM      NotificationKind = 1
	NotificationKind_NOTIFICATION_KIND_BOOKING     NotificationKind = 2
	NotificationKind_NOTIFICATION_KIND_EXPERIMENT  NotificationKind = 3

	NotificationKind_NOTIFICATION_KIND_REMINDER NotificationKind = 4
)

var (
	NotificationKind_name = map[int32]string{
		0: "NOTIFICATION_KIND_UNSPECIFIED",
		1: "NOTIFICATION_KIND_SYSTEM",
		2: "NOTIFICATION_KIND_BOOKING",
		3: "NOTIFICATION_KIND_EXPERIMENT",
		4: "NOTIFICATION_KIND_REMINDER",
	}
	NotificationKind_value = map[string]int32{
		"NOTIFICATION_KIND_UNSPECIFIED": 0,
		"NOTIFICATION_KIND_SYSTEM":      1,
		"NOTIFICATION_KIND_BOOKING":     2,
		"NOTIFICATION_KIND_EXPERIMENT":  3,
		"NOTIFICATION_KIND_REMINDER":    4,
	}
)

func (x NotificationKind) Enum() *NotificationKind {
	p := new(NotificationKind)
	*p = x
	return p
}

func (x NotificationKind) String() string {
	return protoimpl.X.EnumStringOf(x.Descriptor(), protoreflect.EnumNumber(x))
}

func (NotificationKind) Descriptor() protoreflect.EnumDescriptor {
	return file_nii_notifications_v1_notifications_proto_enumTypes[0].Descriptor()
}

func (NotificationKind) Type() protoreflect.EnumType {
	return &file_nii_notifications_v1_notifications_proto_enumTypes[0]
}

func (x NotificationKind) Number() protoreflect.EnumNumber {
	return protoreflect.EnumNumber(x)
}

func (NotificationKind) EnumDescriptor() ([]byte, []int) {
	return file_nii_notifications_v1_notifications_proto_rawDescGZIP(), []int{0}
}

type Notification struct {
	state protoimpl.MessageState `protogen:"open.v1"`
	Id    string                 `protobuf:"bytes,1,opt,name=id,proto3" json:"id,omitempty"`
	Kind  NotificationKind       `protobuf:"varint,2,opt,name=kind,proto3,enum=nii.notifications.v1.NotificationKind" json:"kind,omitempty"`
	Title string                 `protobuf:"bytes,3,opt,name=title,proto3" json:"title,omitempty"`
	Body  string                 `protobuf:"bytes,4,opt,name=body,proto3" json:"body,omitempty"`

	Topic string `protobuf:"bytes,5,opt,name=topic,proto3" json:"topic,omitempty"`
	Read  bool   `protobuf:"varint,6,opt,name=read,proto3" json:"read,omitempty"`

	CreatedAt string `protobuf:"bytes,7,opt,name=created_at,json=createdAt,proto3" json:"created_at,omitempty"`

	RemindAt string `protobuf:"bytes,8,opt,name=remind_at,json=remindAt,proto3" json:"remind_at,omitempty"`

	LabName       string `protobuf:"bytes,9,opt,name=lab_name,json=labName,proto3" json:"lab_name,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *Notification) Reset() {
	*x = Notification{}
	mi := &file_nii_notifications_v1_notifications_proto_msgTypes[0]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *Notification) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*Notification) ProtoMessage() {}

func (x *Notification) ProtoReflect() protoreflect.Message {
	mi := &file_nii_notifications_v1_notifications_proto_msgTypes[0]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*Notification) Descriptor() ([]byte, []int) {
	return file_nii_notifications_v1_notifications_proto_rawDescGZIP(), []int{0}
}

func (x *Notification) GetId() string {
	if x != nil {
		return x.Id
	}
	return ""
}

func (x *Notification) GetKind() NotificationKind {
	if x != nil {
		return x.Kind
	}
	return NotificationKind_NOTIFICATION_KIND_UNSPECIFIED
}

func (x *Notification) GetTitle() string {
	if x != nil {
		return x.Title
	}
	return ""
}

func (x *Notification) GetBody() string {
	if x != nil {
		return x.Body
	}
	return ""
}

func (x *Notification) GetTopic() string {
	if x != nil {
		return x.Topic
	}
	return ""
}

func (x *Notification) GetRead() bool {
	if x != nil {
		return x.Read
	}
	return false
}

func (x *Notification) GetCreatedAt() string {
	if x != nil {
		return x.CreatedAt
	}
	return ""
}

func (x *Notification) GetRemindAt() string {
	if x != nil {
		return x.RemindAt
	}
	return ""
}

func (x *Notification) GetLabName() string {
	if x != nil {
		return x.LabName
	}
	return ""
}

type Subscription struct {
	state protoimpl.MessageState `protogen:"open.v1"`
	Id    string                 `protobuf:"bytes,1,opt,name=id,proto3" json:"id,omitempty"`

	Topic string `protobuf:"bytes,2,opt,name=topic,proto3" json:"topic,omitempty"`

	CreatedAt     string `protobuf:"bytes,3,opt,name=created_at,json=createdAt,proto3" json:"created_at,omitempty"`
	LabName       string `protobuf:"bytes,4,opt,name=lab_name,json=labName,proto3" json:"lab_name,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *Subscription) Reset() {
	*x = Subscription{}
	mi := &file_nii_notifications_v1_notifications_proto_msgTypes[1]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *Subscription) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*Subscription) ProtoMessage() {}

func (x *Subscription) ProtoReflect() protoreflect.Message {
	mi := &file_nii_notifications_v1_notifications_proto_msgTypes[1]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*Subscription) Descriptor() ([]byte, []int) {
	return file_nii_notifications_v1_notifications_proto_rawDescGZIP(), []int{1}
}

func (x *Subscription) GetId() string {
	if x != nil {
		return x.Id
	}
	return ""
}

func (x *Subscription) GetTopic() string {
	if x != nil {
		return x.Topic
	}
	return ""
}

func (x *Subscription) GetCreatedAt() string {
	if x != nil {
		return x.CreatedAt
	}
	return ""
}

func (x *Subscription) GetLabName() string {
	if x != nil {
		return x.LabName
	}
	return ""
}

type ListNotificationsRequest struct {
	state      protoimpl.MessageState `protogen:"open.v1"`
	UnreadOnly bool                   `protobuf:"varint,1,opt,name=unread_only,json=unreadOnly,proto3" json:"unread_only,omitempty"`

	Limit  int32 `protobuf:"varint,2,opt,name=limit,proto3" json:"limit,omitempty"`
	Offset int32 `protobuf:"varint,3,opt,name=offset,proto3" json:"offset,omitempty"`

	Topic         string `protobuf:"bytes,4,opt,name=topic,proto3" json:"topic,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *ListNotificationsRequest) Reset() {
	*x = ListNotificationsRequest{}
	mi := &file_nii_notifications_v1_notifications_proto_msgTypes[2]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *ListNotificationsRequest) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*ListNotificationsRequest) ProtoMessage() {}

func (x *ListNotificationsRequest) ProtoReflect() protoreflect.Message {
	mi := &file_nii_notifications_v1_notifications_proto_msgTypes[2]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*ListNotificationsRequest) Descriptor() ([]byte, []int) {
	return file_nii_notifications_v1_notifications_proto_rawDescGZIP(), []int{2}
}

func (x *ListNotificationsRequest) GetUnreadOnly() bool {
	if x != nil {
		return x.UnreadOnly
	}
	return false
}

func (x *ListNotificationsRequest) GetLimit() int32 {
	if x != nil {
		return x.Limit
	}
	return 0
}

func (x *ListNotificationsRequest) GetOffset() int32 {
	if x != nil {
		return x.Offset
	}
	return 0
}

func (x *ListNotificationsRequest) GetTopic() string {
	if x != nil {
		return x.Topic
	}
	return ""
}

type ListNotificationsResponse struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	Notifications []*Notification        `protobuf:"bytes,1,rep,name=notifications,proto3" json:"notifications,omitempty"`
	UnreadCount   int32                  `protobuf:"varint,2,opt,name=unread_count,json=unreadCount,proto3" json:"unread_count,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *ListNotificationsResponse) Reset() {
	*x = ListNotificationsResponse{}
	mi := &file_nii_notifications_v1_notifications_proto_msgTypes[3]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *ListNotificationsResponse) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*ListNotificationsResponse) ProtoMessage() {}

func (x *ListNotificationsResponse) ProtoReflect() protoreflect.Message {
	mi := &file_nii_notifications_v1_notifications_proto_msgTypes[3]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*ListNotificationsResponse) Descriptor() ([]byte, []int) {
	return file_nii_notifications_v1_notifications_proto_rawDescGZIP(), []int{3}
}

func (x *ListNotificationsResponse) GetNotifications() []*Notification {
	if x != nil {
		return x.Notifications
	}
	return nil
}

func (x *ListNotificationsResponse) GetUnreadCount() int32 {
	if x != nil {
		return x.UnreadCount
	}
	return 0
}

type MarkReadRequest struct {
	state          protoimpl.MessageState `protogen:"open.v1"`
	NotificationId string                 `protobuf:"bytes,1,opt,name=notification_id,json=notificationId,proto3" json:"notification_id,omitempty"`
	unknownFields  protoimpl.UnknownFields
	sizeCache      protoimpl.SizeCache
}

func (x *MarkReadRequest) Reset() {
	*x = MarkReadRequest{}
	mi := &file_nii_notifications_v1_notifications_proto_msgTypes[4]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *MarkReadRequest) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*MarkReadRequest) ProtoMessage() {}

func (x *MarkReadRequest) ProtoReflect() protoreflect.Message {
	mi := &file_nii_notifications_v1_notifications_proto_msgTypes[4]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*MarkReadRequest) Descriptor() ([]byte, []int) {
	return file_nii_notifications_v1_notifications_proto_rawDescGZIP(), []int{4}
}

func (x *MarkReadRequest) GetNotificationId() string {
	if x != nil {
		return x.NotificationId
	}
	return ""
}

type CreateReminderRequest struct {
	state protoimpl.MessageState `protogen:"open.v1"`

	Title string `protobuf:"bytes,1,opt,name=title,proto3" json:"title,omitempty"`

	Body string `protobuf:"bytes,2,opt,name=body,proto3" json:"body,omitempty"`

	RemindAt string `protobuf:"bytes,3,opt,name=remind_at,json=remindAt,proto3" json:"remind_at,omitempty"`

	Topic         string `protobuf:"bytes,4,opt,name=topic,proto3" json:"topic,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *CreateReminderRequest) Reset() {
	*x = CreateReminderRequest{}
	mi := &file_nii_notifications_v1_notifications_proto_msgTypes[5]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *CreateReminderRequest) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*CreateReminderRequest) ProtoMessage() {}

func (x *CreateReminderRequest) ProtoReflect() protoreflect.Message {
	mi := &file_nii_notifications_v1_notifications_proto_msgTypes[5]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*CreateReminderRequest) Descriptor() ([]byte, []int) {
	return file_nii_notifications_v1_notifications_proto_rawDescGZIP(), []int{5}
}

func (x *CreateReminderRequest) GetTitle() string {
	if x != nil {
		return x.Title
	}
	return ""
}

func (x *CreateReminderRequest) GetBody() string {
	if x != nil {
		return x.Body
	}
	return ""
}

func (x *CreateReminderRequest) GetRemindAt() string {
	if x != nil {
		return x.RemindAt
	}
	return ""
}

func (x *CreateReminderRequest) GetTopic() string {
	if x != nil {
		return x.Topic
	}
	return ""
}

type SubscribeRequest struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	Topic         string                 `protobuf:"bytes,1,opt,name=topic,proto3" json:"topic,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *SubscribeRequest) Reset() {
	*x = SubscribeRequest{}
	mi := &file_nii_notifications_v1_notifications_proto_msgTypes[6]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *SubscribeRequest) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*SubscribeRequest) ProtoMessage() {}

func (x *SubscribeRequest) ProtoReflect() protoreflect.Message {
	mi := &file_nii_notifications_v1_notifications_proto_msgTypes[6]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*SubscribeRequest) Descriptor() ([]byte, []int) {
	return file_nii_notifications_v1_notifications_proto_rawDescGZIP(), []int{6}
}

func (x *SubscribeRequest) GetTopic() string {
	if x != nil {
		return x.Topic
	}
	return ""
}

type ListSubscriptionsRequest struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *ListSubscriptionsRequest) Reset() {
	*x = ListSubscriptionsRequest{}
	mi := &file_nii_notifications_v1_notifications_proto_msgTypes[7]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *ListSubscriptionsRequest) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*ListSubscriptionsRequest) ProtoMessage() {}

func (x *ListSubscriptionsRequest) ProtoReflect() protoreflect.Message {
	mi := &file_nii_notifications_v1_notifications_proto_msgTypes[7]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*ListSubscriptionsRequest) Descriptor() ([]byte, []int) {
	return file_nii_notifications_v1_notifications_proto_rawDescGZIP(), []int{7}
}

type ListSubscriptionsResponse struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	Subscriptions []*Subscription        `protobuf:"bytes,1,rep,name=subscriptions,proto3" json:"subscriptions,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *ListSubscriptionsResponse) Reset() {
	*x = ListSubscriptionsResponse{}
	mi := &file_nii_notifications_v1_notifications_proto_msgTypes[8]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *ListSubscriptionsResponse) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*ListSubscriptionsResponse) ProtoMessage() {}

func (x *ListSubscriptionsResponse) ProtoReflect() protoreflect.Message {
	mi := &file_nii_notifications_v1_notifications_proto_msgTypes[8]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*ListSubscriptionsResponse) Descriptor() ([]byte, []int) {
	return file_nii_notifications_v1_notifications_proto_rawDescGZIP(), []int{8}
}

func (x *ListSubscriptionsResponse) GetSubscriptions() []*Subscription {
	if x != nil {
		return x.Subscriptions
	}
	return nil
}

type UnsubscribeRequest struct {
	state          protoimpl.MessageState `protogen:"open.v1"`
	SubscriptionId string                 `protobuf:"bytes,1,opt,name=subscription_id,json=subscriptionId,proto3" json:"subscription_id,omitempty"`
	unknownFields  protoimpl.UnknownFields
	sizeCache      protoimpl.SizeCache
}

func (x *UnsubscribeRequest) Reset() {
	*x = UnsubscribeRequest{}
	mi := &file_nii_notifications_v1_notifications_proto_msgTypes[9]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *UnsubscribeRequest) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*UnsubscribeRequest) ProtoMessage() {}

func (x *UnsubscribeRequest) ProtoReflect() protoreflect.Message {
	mi := &file_nii_notifications_v1_notifications_proto_msgTypes[9]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*UnsubscribeRequest) Descriptor() ([]byte, []int) {
	return file_nii_notifications_v1_notifications_proto_rawDescGZIP(), []int{9}
}

func (x *UnsubscribeRequest) GetSubscriptionId() string {
	if x != nil {
		return x.SubscriptionId
	}
	return ""
}

type UnsubscribeResponse struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *UnsubscribeResponse) Reset() {
	*x = UnsubscribeResponse{}
	mi := &file_nii_notifications_v1_notifications_proto_msgTypes[10]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *UnsubscribeResponse) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*UnsubscribeResponse) ProtoMessage() {}

func (x *UnsubscribeResponse) ProtoReflect() protoreflect.Message {
	mi := &file_nii_notifications_v1_notifications_proto_msgTypes[10]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*UnsubscribeResponse) Descriptor() ([]byte, []int) {
	return file_nii_notifications_v1_notifications_proto_rawDescGZIP(), []int{10}
}

type PreviewNotificationRequest struct {
	state protoimpl.MessageState `protogen:"open.v1"`

	EventType string `protobuf:"bytes,1,opt,name=event_type,json=eventType,proto3" json:"event_type,omitempty"`

	Payload       []byte `protobuf:"bytes,2,opt,name=payload,proto3" json:"payload,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *PreviewNotificationRequest) Reset() {
	*x = PreviewNotificationRequest{}
	mi := &file_nii_notifications_v1_notifications_proto_msgTypes[11]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *PreviewNotificationRequest) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*PreviewNotificationRequest) ProtoMessage() {}

func (x *PreviewNotificationRequest) ProtoReflect() protoreflect.Message {
	mi := &file_nii_notifications_v1_notifications_proto_msgTypes[11]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*PreviewNotificationRequest) Descriptor() ([]byte, []int) {
	return file_nii_notifications_v1_notifications_proto_rawDescGZIP(), []int{11}
}

func (x *PreviewNotificationRequest) GetEventType() string {
	if x != nil {
		return x.EventType
	}
	return ""
}

func (x *PreviewNotificationRequest) GetPayload() []byte {
	if x != nil {
		return x.Payload
	}
	return nil
}

type PreviewNotificationResponse struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	Title         string                 `protobuf:"bytes,1,opt,name=title,proto3" json:"title,omitempty"`
	Body          string                 `protobuf:"bytes,2,opt,name=body,proto3" json:"body,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *PreviewNotificationResponse) Reset() {
	*x = PreviewNotificationResponse{}
	mi := &file_nii_notifications_v1_notifications_proto_msgTypes[12]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *PreviewNotificationResponse) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*PreviewNotificationResponse) ProtoMessage() {}

func (x *PreviewNotificationResponse) ProtoReflect() protoreflect.Message {
	mi := &file_nii_notifications_v1_notifications_proto_msgTypes[12]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*PreviewNotificationResponse) Descriptor() ([]byte, []int) {
	return file_nii_notifications_v1_notifications_proto_rawDescGZIP(), []int{12}
}

func (x *PreviewNotificationResponse) GetTitle() string {
	if x != nil {
		return x.Title
	}
	return ""
}

func (x *PreviewNotificationResponse) GetBody() string {
	if x != nil {
		return x.Body
	}
	return ""
}

type PublishRequest struct {
	state protoimpl.MessageState `protogen:"open.v1"`

	EventType string `protobuf:"bytes,1,opt,name=event_type,json=eventType,proto3" json:"event_type,omitempty"`

	Topic string `protobuf:"bytes,2,opt,name=topic,proto3" json:"topic,omitempty"`

	RecipientId   string `protobuf:"bytes,3,opt,name=recipient_id,json=recipientId,proto3" json:"recipient_id,omitempty"`
	Payload       []byte `protobuf:"bytes,4,opt,name=payload,proto3" json:"payload,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *PublishRequest) Reset() {
	*x = PublishRequest{}
	mi := &file_nii_notifications_v1_notifications_proto_msgTypes[13]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *PublishRequest) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*PublishRequest) ProtoMessage() {}

func (x *PublishRequest) ProtoReflect() protoreflect.Message {
	mi := &file_nii_notifications_v1_notifications_proto_msgTypes[13]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*PublishRequest) Descriptor() ([]byte, []int) {
	return file_nii_notifications_v1_notifications_proto_rawDescGZIP(), []int{13}
}

func (x *PublishRequest) GetEventType() string {
	if x != nil {
		return x.EventType
	}
	return ""
}

func (x *PublishRequest) GetTopic() string {
	if x != nil {
		return x.Topic
	}
	return ""
}

func (x *PublishRequest) GetRecipientId() string {
	if x != nil {
		return x.RecipientId
	}
	return ""
}

func (x *PublishRequest) GetPayload() []byte {
	if x != nil {
		return x.Payload
	}
	return nil
}

type PublishResponse struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	Delivered     int32                  `protobuf:"varint,1,opt,name=delivered,proto3" json:"delivered,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *PublishResponse) Reset() {
	*x = PublishResponse{}
	mi := &file_nii_notifications_v1_notifications_proto_msgTypes[14]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *PublishResponse) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*PublishResponse) ProtoMessage() {}

func (x *PublishResponse) ProtoReflect() protoreflect.Message {
	mi := &file_nii_notifications_v1_notifications_proto_msgTypes[14]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*PublishResponse) Descriptor() ([]byte, []int) {
	return file_nii_notifications_v1_notifications_proto_rawDescGZIP(), []int{14}
}

func (x *PublishResponse) GetDelivered() int32 {
	if x != nil {
		return x.Delivered
	}
	return 0
}

var File_nii_notifications_v1_notifications_proto protoreflect.FileDescriptor

const file_nii_notifications_v1_notifications_proto_rawDesc = "" +
	"\n" +
	"(nii/notifications/v1/notifications.proto\x12\x14nii.notifications.v1\x1a\x1cgoogle/api/annotations.proto\"\x85\x02\n" +
	"\fNotification\x12\x0e\n" +
	"\x02id\x18\x01 \x01(\tR\x02id\x12:\n" +
	"\x04kind\x18\x02 \x01(\x0e2&.nii.notifications.v1.NotificationKindR\x04kind\x12\x14\n" +
	"\x05title\x18\x03 \x01(\tR\x05title\x12\x12\n" +
	"\x04body\x18\x04 \x01(\tR\x04body\x12\x14\n" +
	"\x05topic\x18\x05 \x01(\tR\x05topic\x12\x12\n" +
	"\x04read\x18\x06 \x01(\bR\x04read\x12\x1d\n" +
	"\n" +
	"created_at\x18\a \x01(\tR\tcreatedAt\x12\x1b\n" +
	"\tremind_at\x18\b \x01(\tR\bremindAt\x12\x19\n" +
	"\blab_name\x18\t \x01(\tR\alabName\"n\n" +
	"\fSubscription\x12\x0e\n" +
	"\x02id\x18\x01 \x01(\tR\x02id\x12\x14\n" +
	"\x05topic\x18\x02 \x01(\tR\x05topic\x12\x1d\n" +
	"\n" +
	"created_at\x18\x03 \x01(\tR\tcreatedAt\x12\x19\n" +
	"\blab_name\x18\x04 \x01(\tR\alabName\"\x7f\n" +
	"\x18ListNotificationsRequest\x12\x1f\n" +
	"\vunread_only\x18\x01 \x01(\bR\n" +
	"unreadOnly\x12\x14\n" +
	"\x05limit\x18\x02 \x01(\x05R\x05limit\x12\x16\n" +
	"\x06offset\x18\x03 \x01(\x05R\x06offset\x12\x14\n" +
	"\x05topic\x18\x04 \x01(\tR\x05topic\"\x88\x01\n" +
	"\x19ListNotificationsResponse\x12H\n" +
	"\rnotifications\x18\x01 \x03(\v2\".nii.notifications.v1.NotificationR\rnotifications\x12!\n" +
	"\funread_count\x18\x02 \x01(\x05R\vunreadCount\":\n" +
	"\x0fMarkReadRequest\x12'\n" +
	"\x0fnotification_id\x18\x01 \x01(\tR\x0enotificationId\"t\n" +
	"\x15CreateReminderRequest\x12\x14\n" +
	"\x05title\x18\x01 \x01(\tR\x05title\x12\x12\n" +
	"\x04body\x18\x02 \x01(\tR\x04body\x12\x1b\n" +
	"\tremind_at\x18\x03 \x01(\tR\bremindAt\x12\x14\n" +
	"\x05topic\x18\x04 \x01(\tR\x05topic\"(\n" +
	"\x10SubscribeRequest\x12\x14\n" +
	"\x05topic\x18\x01 \x01(\tR\x05topic\"\x1a\n" +
	"\x18ListSubscriptionsRequest\"e\n" +
	"\x19ListSubscriptionsResponse\x12H\n" +
	"\rsubscriptions\x18\x01 \x03(\v2\".nii.notifications.v1.SubscriptionR\rsubscriptions\"=\n" +
	"\x12UnsubscribeRequest\x12'\n" +
	"\x0fsubscription_id\x18\x01 \x01(\tR\x0esubscriptionId\"\x15\n" +
	"\x13UnsubscribeResponse\"U\n" +
	"\x1aPreviewNotificationRequest\x12\x1d\n" +
	"\n" +
	"event_type\x18\x01 \x01(\tR\teventType\x12\x18\n" +
	"\apayload\x18\x02 \x01(\fR\apayload\"G\n" +
	"\x1bPreviewNotificationResponse\x12\x14\n" +
	"\x05title\x18\x01 \x01(\tR\x05title\x12\x12\n" +
	"\x04body\x18\x02 \x01(\tR\x04body\"\x82\x01\n" +
	"\x0ePublishRequest\x12\x1d\n" +
	"\n" +
	"event_type\x18\x01 \x01(\tR\teventType\x12\x14\n" +
	"\x05topic\x18\x02 \x01(\tR\x05topic\x12!\n" +
	"\frecipient_id\x18\x03 \x01(\tR\vrecipientId\x12\x18\n" +
	"\apayload\x18\x04 \x01(\fR\apayload\"/\n" +
	"\x0fPublishResponse\x12\x1c\n" +
	"\tdelivered\x18\x01 \x01(\x05R\tdelivered*\xb4\x01\n" +
	"\x10NotificationKind\x12!\n" +
	"\x1dNOTIFICATION_KIND_UNSPECIFIED\x10\x00\x12\x1c\n" +
	"\x18NOTIFICATION_KIND_SYSTEM\x10\x01\x12\x1d\n" +
	"\x19NOTIFICATION_KIND_BOOKING\x10\x02\x12 \n" +
	"\x1cNOTIFICATION_KIND_EXPERIMENT\x10\x03\x12\x1e\n" +
	"\x1aNOTIFICATION_KIND_REMINDER\x10\x042\x8b\b\n" +
	"\x13NotificationService\x12\x93\x01\n" +
	"\x11ListNotifications\x12..nii.notifications.v1.ListNotificationsRequest\x1a/.nii.notifications.v1.ListNotificationsResponse\"\x1d\x82\xd3\xe4\x93\x02\x17\x12\x15/api/v1/notifications\x12\x8e\x01\n" +
	"\bMarkRead\x12%.nii.notifications.v1.MarkReadRequest\x1a\".nii.notifications.v1.Notification\"7\x82\xd3\xe4\x93\x021:\x01*\",/api/v1/notifications/{notification_id}:read\x12\x7f\n" +
	"\x0eCreateReminder\x12+.nii.notifications.v1.CreateReminderRequest\x1a\".nii.notifications.v1.Notification\"\x1c\x82\xd3\xe4\x93\x02\x16:\x01*\"\x11/api/v1/reminders\x12y\n" +
	"\tSubscribe\x12&.nii.notifications.v1.SubscribeRequest\x1a\".nii.notifications.v1.Subscription\" \x82\xd3\xe4\x93\x02\x1a:\x01*\"\x15/api/v1/subscriptions\x12\x93\x01\n" +
	"\x11ListSubscriptions\x12..nii.notifications.v1.ListSubscriptionsRequest\x1a/.nii.notifications.v1.ListSubscriptionsResponse\"\x1d\x82\xd3\xe4\x93\x02\x17\x12\x15/api/v1/subscriptions\x12\x93\x01\n" +
	"\vUnsubscribe\x12(.nii.notifications.v1.UnsubscribeRequest\x1a).nii.notifications.v1.UnsubscribeResponse\"/\x82\xd3\xe4\x93\x02)*'/api/v1/subscriptions/{subscription_id}\x12\xa4\x01\n" +
	"\x13PreviewNotification\x120.nii.notifications.v1.PreviewNotificationRequest\x1a1.nii.notifications.v1.PreviewNotificationResponse\"(\x82\xd3\xe4\x93\x02\":\x01*\"\x1d/api/v1/notifications:preview2n\n" +
	"\x14NotificationInternal\x12V\n" +
	"\aPublish\x12$.nii.notifications.v1.PublishRequest\x1a%.nii.notifications.v1.PublishResponseB8Z6nii-portal/gen/go/nii/notifications/v1;notificationsv1b\x06proto3"

var (
	file_nii_notifications_v1_notifications_proto_rawDescOnce sync.Once
	file_nii_notifications_v1_notifications_proto_rawDescData []byte
)

func file_nii_notifications_v1_notifications_proto_rawDescGZIP() []byte {
	file_nii_notifications_v1_notifications_proto_rawDescOnce.Do(func() {
		file_nii_notifications_v1_notifications_proto_rawDescData = protoimpl.X.CompressGZIP(unsafe.Slice(unsafe.StringData(file_nii_notifications_v1_notifications_proto_rawDesc), len(file_nii_notifications_v1_notifications_proto_rawDesc)))
	})
	return file_nii_notifications_v1_notifications_proto_rawDescData
}

var file_nii_notifications_v1_notifications_proto_enumTypes = make([]protoimpl.EnumInfo, 1)
var file_nii_notifications_v1_notifications_proto_msgTypes = make([]protoimpl.MessageInfo, 15)
var file_nii_notifications_v1_notifications_proto_goTypes = []any{
	(NotificationKind)(0),
	(*Notification)(nil),
	(*Subscription)(nil),
	(*ListNotificationsRequest)(nil),
	(*ListNotificationsResponse)(nil),
	(*MarkReadRequest)(nil),
	(*CreateReminderRequest)(nil),
	(*SubscribeRequest)(nil),
	(*ListSubscriptionsRequest)(nil),
	(*ListSubscriptionsResponse)(nil),
	(*UnsubscribeRequest)(nil),
	(*UnsubscribeResponse)(nil),
	(*PreviewNotificationRequest)(nil),
	(*PreviewNotificationResponse)(nil),
	(*PublishRequest)(nil),
	(*PublishResponse)(nil),
}
var file_nii_notifications_v1_notifications_proto_depIdxs = []int32{
	0,
	1,
	2,
	3,
	5,
	6,
	7,
	8,
	10,
	12,
	14,
	4,
	1,
	1,
	2,
	9,
	11,
	13,
	15,
	11,
	3,
	3,
	3,
	0,
}

func init() { file_nii_notifications_v1_notifications_proto_init() }
func file_nii_notifications_v1_notifications_proto_init() {
	if File_nii_notifications_v1_notifications_proto != nil {
		return
	}
	type x struct{}
	out := protoimpl.TypeBuilder{
		File: protoimpl.DescBuilder{
			GoPackagePath: reflect.TypeOf(x{}).PkgPath(),
			RawDescriptor: unsafe.Slice(unsafe.StringData(file_nii_notifications_v1_notifications_proto_rawDesc), len(file_nii_notifications_v1_notifications_proto_rawDesc)),
			NumEnums:      1,
			NumMessages:   15,
			NumExtensions: 0,
			NumServices:   2,
		},
		GoTypes:           file_nii_notifications_v1_notifications_proto_goTypes,
		DependencyIndexes: file_nii_notifications_v1_notifications_proto_depIdxs,
		EnumInfos:         file_nii_notifications_v1_notifications_proto_enumTypes,
		MessageInfos:      file_nii_notifications_v1_notifications_proto_msgTypes,
	}.Build()
	File_nii_notifications_v1_notifications_proto = out.File
	file_nii_notifications_v1_notifications_proto_goTypes = nil
	file_nii_notifications_v1_notifications_proto_depIdxs = nil
}
