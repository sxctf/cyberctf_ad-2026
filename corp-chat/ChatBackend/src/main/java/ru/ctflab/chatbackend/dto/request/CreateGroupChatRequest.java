package ru.ctflab.chatbackend.dto.request;

import java.util.List;

public record CreateGroupChatRequest(String title, List<String> memberUsernames) {
}
