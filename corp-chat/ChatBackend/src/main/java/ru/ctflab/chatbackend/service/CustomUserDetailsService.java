package ru.ctflab.chatbackend.service;

import jakarta.servlet.http.HttpServletRequest;
import org.springframework.security.core.authority.AuthorityUtils;
import org.springframework.security.core.userdetails.AuthenticationUserDetailsService;
import org.springframework.security.core.userdetails.User;
import org.springframework.security.core.userdetails.UserDetails;
import org.springframework.security.core.userdetails.UserDetailsService;
import org.springframework.security.core.userdetails.UsernameNotFoundException;
import org.springframework.security.web.authentication.preauth.PreAuthenticatedAuthenticationToken;
import org.springframework.stereotype.Service;
import org.springframework.transaction.annotation.Transactional;
import ru.ctflab.chatbackend.dto.UserDto;
import ru.ctflab.chatbackend.model.UserEntity;
import ru.ctflab.chatbackend.repository.UserRepository;

import javax.naming.ldap.LdapName;
import javax.naming.ldap.Rdn;
import java.security.cert.X509Certificate;
import java.time.Instant;

@Service
public class CustomUserDetailsService implements AppUserDetailsService{

	private final UserRepository userRepository;

	public CustomUserDetailsService(UserRepository userRepository) {
		this.userRepository = userRepository;
	}

	@Override
	@Transactional
	public UserDetails loadUserDetails(PreAuthenticatedAuthenticationToken token) throws UsernameNotFoundException {
		String uid = token.getName();
		String cn = null;

		if (token.getCredentials() instanceof X509Certificate cert) {
			cn = extractCommonName(cert);
		}

		return syncUserAndBuildDetails(uid, cn);
	}

	@Override
	@Transactional
	public UserDetails loadUserByUsername(String uid) throws UsernameNotFoundException {
		return syncUserAndBuildDetails(uid, null);
	}

	private UserDetails syncUserAndBuildDetails(String uid, String cn) {
		String initialDisplayName = (cn != null && !cn.isBlank()) ? cn : uid;

		UserEntity user = userRepository.findByUsername(uid)
				.orElseGet(() -> userRepository.save(new UserEntity(uid, initialDisplayName)));

		if (user.getDisplayName().equals(uid) && cn != null && !cn.isBlank()) {
			user.setDisplayName(cn);
		}

		user.setLastSeenAt(Instant.now());
		userRepository.save(user);

		return new User(
				user.getUsername(),
				"",
				AuthorityUtils.commaSeparatedStringToAuthorityList("ROLE_USER")
		);
	}

	@Transactional(readOnly = true)
	@Override
	public UserDto getUserProfile(String uid) {
		UserEntity user = userRepository.findByUsername(uid)
				.orElseThrow(() -> new UsernameNotFoundException("Пользователь не найден: " + uid));
		return new UserDto(user.getUsername(), user.getDisplayName(), user.getLastSeenAt());
	}

	private String extractCommonName(X509Certificate cert) {
		try {
			String dn = cert.getSubjectX500Principal().getName();
			LdapName ldapDN = new LdapName(dn);
			for (Rdn rdn : ldapDN.getRdns()) {
				if ("CN".equalsIgnoreCase(rdn.getType())) {
					return rdn.getValue().toString();
				}
			}
		} catch (Exception ignored) {
		}
		return null;
	}

}
