package ru.ctflab.model;

import jakarta.persistence.Column;
import jakarta.persistence.Entity;
import jakarta.persistence.Id;
import jakarta.persistence.Table;

@Entity
@Table(name = "user_identities")
public class UserIdentity {

	@Id
	private String uid;
	@Column(name = "password_hash")
	private String passwordHash;

	public UserIdentity() {}

	public UserIdentity(String uid, String passwordHash) {
		this.uid = uid;
		this.passwordHash = passwordHash;
	}

	public String getUid() { return uid; }
	public void setUid(String uid) { this.uid = uid; }
	public String getPasswordHash() { return passwordHash; }
	public void setPasswordHash(String passwordHash) { this.passwordHash = passwordHash; }
}
