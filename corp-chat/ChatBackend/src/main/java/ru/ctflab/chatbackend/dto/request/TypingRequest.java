package ru.ctflab.chatbackend.dto.request;

public record TypingRequest(Long chatId, boolean isTyping) {}
