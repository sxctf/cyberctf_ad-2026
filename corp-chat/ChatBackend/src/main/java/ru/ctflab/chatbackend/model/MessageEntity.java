package ru.ctflab.chatbackend.model;

import jakarta.persistence.*;
import java.time.Instant;

@Entity
@Table(name = "messages", indexes = {
		@Index(name = "idx_messages_chat_id", columnList = "chat_id, id")
})
public class MessageEntity {

	@Id
	@GeneratedValue(strategy = GenerationType.IDENTITY)
	private Long id;

	@ManyToOne(fetch = FetchType.LAZY, optional = false)
	@JoinColumn(name = "chat_id", nullable = false)
	private ChatEntity chat;

	@ManyToOne(fetch = FetchType.EAGER, optional = false)
	@JoinColumn(name = "sender_username", nullable = false)
	private UserEntity sender;

	@Column(name = "content", nullable = false, length = 4096)
	private String content;

	@Column(name = "sent_at", nullable = false, updatable = false)
	private Instant sentAt = Instant.now();

	@Column(name = "client_message_id", length = 64)
	private String clientMessageId;

	public MessageEntity() {}

	public MessageEntity(ChatEntity chat, UserEntity sender, String content, String clientMessageId) {
		this.chat = chat;
		this.sender = sender;
		this.content = content;
		this.clientMessageId = clientMessageId;
	}

	public Long getId() { return id; }
	public ChatEntity getChat() { return chat; }
	public UserEntity getSender() { return sender; }
	public String getContent() { return content; }
	public void setContent(String content) { this.content = content; }
	public Instant getSentAt() { return sentAt; }
	public String getClientMessageId() { return clientMessageId; }
	public void setClientMessageId(String clientMessageId) { this.clientMessageId = clientMessageId; }
}
