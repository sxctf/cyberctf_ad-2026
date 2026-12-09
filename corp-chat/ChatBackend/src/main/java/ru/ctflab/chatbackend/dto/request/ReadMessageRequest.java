package ru.ctflab.chatbackend.dto.request;

public record ReadMessageRequest(Long chatId, Long lastReadMessageId) {
}
