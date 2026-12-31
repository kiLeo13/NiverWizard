package appevent

type UseCases struct {
	Create           *CreateUseCase
	Update           *UpdateUseCase
	List             *ListUseCase
	ListMembers      *ListMembersUseCase
	Upload           *UploadUseCase
	DeleteAttachment *DeleteAttachmentUseCase
	ListAttachments  *ListAttachmentsUseCase
	Get              *GetUseCase
}
