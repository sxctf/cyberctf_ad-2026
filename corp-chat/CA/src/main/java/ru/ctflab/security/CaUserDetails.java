package ru.ctflab.security;

import ru.ctflab.model.UserIdentity;
import org.springframework.security.core.GrantedAuthority;
import org.springframework.security.core.authority.SimpleGrantedAuthority;
import org.springframework.security.core.userdetails.UserDetails;

import java.util.Collection;
import java.util.List;

public class CaUserDetails implements UserDetails {

	private final UserIdentity userIdentity;

	public CaUserDetails(UserIdentity userIdentity) {
		this.userIdentity = userIdentity;
	}

	public UserIdentity getUserIdentity() {
		return userIdentity;
	}

	@Override
	public Collection<? extends GrantedAuthority> getAuthorities() {
		return List.of(new SimpleGrantedAuthority("ROLE_USER"));
	}

	@Override
	public String getPassword() {
		return userIdentity.getPasswordHash();
	}

	@Override
	public String getUsername() {
		return userIdentity.getUid();
	}

	@Override
	public boolean isAccountNonExpired() { return true; }

	@Override
	public boolean isAccountNonLocked() { return true; }

	@Override
	public boolean isCredentialsNonExpired() { return true; }

	@Override
	public boolean isEnabled() { return true; }
}
