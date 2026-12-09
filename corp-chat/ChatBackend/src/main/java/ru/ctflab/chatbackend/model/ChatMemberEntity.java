package ru.ctflab.chatbackend.model;

import jakarta.persistence.*;

@Entity
@Table(name = "chat_members", uniqueConstraints = {
		@UniqueConstraint(columnNames = {"chat_id", "username"})
})
public class ChatMemberEntity {

	@Id
	@GeneratedValue(strategy = GenerationType.IDENTITY)
	private Long id;

	@ManyToOne(fetch = FetchType.LAZY, optional = false)
	@JoinColumn(name = "chat_id", nullable = false)
	private ChatEntity chat;

	@ManyToOne(fetch = FetchType.EAGER, optional = false)
	@JoinColumn(name = "username", nullable = false)
	private UserEntity user;

	@Column(name = "is_admin", nullable = false)
	private boolean admin = false;

	@Column(name = "last_read_message_id")
	private Long lastReadMessageId = 0L;

	public ChatMemberEntity() {}

	public ChatMemberEntity(ChatEntity chat, UserEntity user, boolean admin) {
		this.chat = chat;
		this.user = user;
		this.admin = admin;
	}

	public Long getId() { return id; }
	public ChatEntity getChat() { return chat; }
	public UserEntity getUser() { return user; }
	public boolean isAdmin() { return admin; }
	public void setAdmin(boolean admin) { this.admin = admin; }
	public Long getLastReadMessageId() { return lastReadMessageId; }
	public void setLastReadMessageId(Long lastReadMessageId) { this.lastReadMessageId = lastReadMessageId; }
}
