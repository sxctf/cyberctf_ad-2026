package ru.ctflab.chatbackend.dto;

import java.time.Instant;

public record MessageDto(
		Long id,
		Long chatId,
		String senderUsername,
		String senderDisplayName,
		String content,
		Instant sentAt,
		String clientMessageId
) {}
