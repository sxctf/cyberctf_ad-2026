package ru.ctflab.chatbackend.dto;

public record ChatEventDto(String type, Long chatId, String actorUsername, Long messageId) {
}
