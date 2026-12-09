package ru.ctflab.chatbackend.controller;

import org.slf4j.Logger;
import org.slf4j.LoggerFactory;
import org.springframework.web.bind.annotation.*;
import ru.ctflab.chatbackend.dto.*;
import ru.ctflab.chatbackend.dto.request.CreateGroupChatRequest;
import ru.ctflab.chatbackend.dto.request.CreatePrivateChatRequest;
import ru.ctflab.chatbackend.service.ChatService;
import java.security.Principal;
import java.util.List;

@RestController
@RequestMapping("/api/v1/chats")
public class ChatRestController {

	private final ChatService chatService;
	private static final Logger log = LoggerFactory.getLogger(ChatRestController.class);

	public ChatRestController(ChatService chatService) {
		this.chatService = chatService;
	}

	@GetMapping
	public List<ChatDto> getMyChats(Principal principal) {
		log.debug("GET /api/v1/chats - user: {}", principal.getName());
		return chatService.getUserChats(principal.getName());
	}

	@PostMapping("/private")
	public ChatDto createPrivateChat(@RequestBody CreatePrivateChatRequest request, Principal principal) {
		log.info("POST /api/v1/chats/private - creator: {}, recipient: {}",
				principal.getName(), request.recipientUsername());
		ChatDto chat = chatService.getOrCreatePrivateChat(principal.getName(), request.recipientUsername());
		log.info("Private chat ready - chatId: {}, creator: {}", chat.id(), principal.getName());
		return chat;
	}

	@PostMapping("/group")
	public ChatDto createGroupChat(@RequestBody CreateGroupChatRequest request, Principal principal) {
		int membersCount = request.memberUsernames() != null ? request.memberUsernames().size() : 0;
		log.info("POST /api/v1/chats/group - creator: {}, title: '{}', membersCount: {}",
				principal.getName(), request.title(), membersCount);
		ChatDto chat = chatService.createGroupChat(principal.getName(), request.title(), request.memberUsernames());
		log.info("Group chat created - chatId: {}, creator: {}", chat.id(), principal.getName());
		return chat;
	}

	@GetMapping("/{chatId}/messages")
	public List<MessageDto> getHistory(
			@PathVariable("chatId") Long chatId,
			@RequestParam(name = "page", defaultValue = "0") int page,
			@RequestParam(name = "size", defaultValue = "50") int size,
			Principal principal) {
		log.debug("GET /api/v1/chats/{}/messages - user: {}, page: {}, size: {}",
				chatId, principal.getName(), page, size);
		return chatService.getChatHistory(chatId, principal.getName(), page, size);
	}
}
