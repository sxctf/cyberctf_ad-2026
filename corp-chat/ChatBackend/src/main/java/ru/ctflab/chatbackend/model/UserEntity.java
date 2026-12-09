package ru.ctflab.chatbackend.model;

import jakarta.persistence.*;
import java.time.Instant;

@Entity
@Table(name = "users")
public class UserEntity {

	@Id
	@Column(name = "username", length = 128, nullable = false)
	private String username; // Значение CN из клиентского сертификата

	@Column(name = "display_name", length = 256)
	private String displayName;

	@Column(name = "created_at", nullable = false, updatable = false)
	private Instant createdAt = Instant.now();

	@Column(name = "last_seen_at")
	private Instant lastSeenAt = Instant.now();

	public UserEntity() {}

	public UserEntity(String username, String displayName) {
		this.username = username;
		this.displayName = displayName;
	}

	public String getUsername() { return username; }
	public void setUsername(String username) { this.username = username; }
	public String getDisplayName() { return displayName; }
	public void setDisplayName(String displayName) { this.displayName = displayName; }
	public Instant getCreatedAt() { return createdAt; }
	public Instant getLastSeenAt() { return lastSeenAt; }
	public void setLastSeenAt(Instant lastSeenAt) { this.lastSeenAt = lastSeenAt; }
}
