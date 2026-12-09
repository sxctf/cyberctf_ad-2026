package ru.ctflab.chatbackend.service;

import org.springframework.security.core.userdetails.AuthenticationUserDetailsService;
import org.springframework.security.core.userdetails.UserDetailsService;
import org.springframework.security.web.authentication.preauth.PreAuthenticatedAuthenticationToken;
import ru.ctflab.chatbackend.dto.UserDto;

public interface AppUserDetailsService extends
		UserDetailsService,
		AuthenticationUserDetailsService<PreAuthenticatedAuthenticationToken> {
	UserDto getUserProfile(String uid);
}
