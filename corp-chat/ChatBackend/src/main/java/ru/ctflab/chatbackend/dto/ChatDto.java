package ru.ctflab.chatbackend.dto;

import ru.ctflab.chatbackend.model.ChatType;
import java.util.List;

public record ChatDto(
		Long id,
		ChatType type,
		String title,
		List<UserDto> members,
		MessageDto lastMessage,
		long unreadCount
) {}
