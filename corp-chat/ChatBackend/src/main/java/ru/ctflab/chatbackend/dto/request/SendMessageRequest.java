package ru.ctflab.chatbackend.dto.request;

public record SendMessageRequest(Long chatId, String content, String clientMessageId) {
}
