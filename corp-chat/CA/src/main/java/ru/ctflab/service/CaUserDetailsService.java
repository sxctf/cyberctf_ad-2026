package ru.ctflab.service;

import org.slf4j.Logger;
import org.slf4j.LoggerFactory;
import org.springframework.security.core.userdetails.UserDetails;
import org.springframework.security.core.userdetails.UserDetailsService;
import org.springframework.security.core.userdetails.UsernameNotFoundException;
import org.springframework.stereotype.Service;
import ru.ctflab.model.UserIdentity;
import ru.ctflab.repository.UserIdentityRepository;
import ru.ctflab.security.CaUserDetails;

@Service
public class CaUserDetailsService implements UserDetailsService {

	private static final Logger log = LoggerFactory.getLogger(CaUserDetailsService.class);

	private final UserIdentityRepository identityRepository;

	public CaUserDetailsService(UserIdentityRepository identityRepository) {
		this.identityRepository = identityRepository;
	}

	@Override
	public UserDetails loadUserByUsername(String uid) throws UsernameNotFoundException {
		UserIdentity identity = identityRepository.findById(uid)
				.orElseThrow(() -> {
					log.warn("[AUTH] Неудачная попытка входа в CA: пользователь с UID='{}' не найден", uid);
					return new UsernameNotFoundException("Пользователь с UID " + uid + " не найден.");
				});

		log.debug("[AUTH] Профиль пользователя UID='{}' успешно загружен для аутентификации", uid);
		return new CaUserDetails(identity);
	}
}
