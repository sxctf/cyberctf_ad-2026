package ru.ctflab.chatbackend.controller;

import jakarta.servlet.http.HttpServletRequest;
import org.slf4j.Logger;
import org.slf4j.LoggerFactory;
import org.springframework.web.bind.annotation.*;
import ru.ctflab.chatbackend.dto.UserDto;
import ru.ctflab.chatbackend.repository.UserRepository;
import ru.ctflab.chatbackend.service.AppUserDetailsService;
import ru.ctflab.chatbackend.service.CustomUserDetailsService;
import java.security.Principal;
import java.util.List;

@RestController
@RequestMapping("/api/v1/users")
public class UserController {

	private final AppUserDetailsService appUserDetailsService;
	private final UserRepository userRepository;
	private static final Logger log = LoggerFactory.getLogger(UserController.class);

	public UserController(AppUserDetailsService appUserDetailsService, UserRepository userRepository) {
		this.appUserDetailsService = appUserDetailsService;
		this.userRepository = userRepository;
	}

	@GetMapping("/me")
	public UserDto getMe(Principal principal) {
		log.debug("GET /api/v1/users/me - user: {}", principal.getName());
		return appUserDetailsService.getUserProfile(principal.getName());
	}

	@GetMapping("/search")
	public List<UserDto> searchUsers(@RequestParam("query") String query, Principal principal) {
		String requester = principal != null ? principal.getName() : "anonymous";
		log.info("GET /api/v1/users/search - user: {}, query: '{}'", requester, query);

		List<UserDto> result = userRepository.searchByQuery(query).stream()
				.map(u -> new UserDto(u.getUsername(), u.getDisplayName(), u.getLastSeenAt()))
				.toList();

		log.debug("GET /api/v1/users/search - found {} users for query '{}'", result.size(), query);
		return result;
	}

	@GetMapping("/active")
	public List<String> getActiveUsernames(Principal principal) {
		String requester = principal != null ? principal.getName() : "anonymous";
		log.debug("GET /api/v1/users/active - user: {}", requester);
		return userRepository.findAllUsernames();
	}


}
