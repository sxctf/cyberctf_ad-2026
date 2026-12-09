package ru.ctflab.chatbackend.dto;

import java.time.Instant;

public record UserDto(
		String username,
		String displayName,
		Instant lastSeenAt
) {}
