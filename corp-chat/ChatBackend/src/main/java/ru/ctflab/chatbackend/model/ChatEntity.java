package ru.ctflab.chatbackend.model;

import jakarta.persistence.*;
import java.time.Instant;
import java.util.HashSet;
import java.util.Set;

@Entity
@Table(name = "chats")
public class ChatEntity {

	@Id
	@GeneratedValue(strategy = GenerationType.IDENTITY)
	private Long id;

	@Enumerated(EnumType.STRING)
	@Column(name = "type", nullable = false, length = 16)
	private ChatType type;

	@Column(name = "title", length = 256)
	private String title; // Заполняется для групповых чатов

	@Column(name = "created_at", nullable = false, updatable = false)
	private Instant createdAt = Instant.now();

	@OneToMany(mappedBy = "chat", cascade = CascadeType.ALL, orphanRemoval = true, fetch = FetchType.LAZY)
	private Set<ChatMemberEntity> members = new HashSet<>();

	public ChatEntity() {}

	public ChatEntity(ChatType type, String title) {
		this.type = type;
		this.title = title;
	}

	public void addMember(UserEntity user, boolean isAdmin) {
		ChatMemberEntity member = new ChatMemberEntity(this, user, isAdmin);
		this.members.add(member);
	}

	public Long getId() { return id; }
	public ChatType getType() { return type; }
	public void setType(ChatType type) { this.type = type; }
	public String getTitle() { return title; }
	public void setTitle(String title) { this.title = title; }
	public Instant getCreatedAt() { return createdAt; }
	public Set<ChatMemberEntity> getMembers() { return members; }
}
