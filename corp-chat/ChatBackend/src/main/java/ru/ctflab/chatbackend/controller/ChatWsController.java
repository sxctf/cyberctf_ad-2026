package ru.ctflab.chatbackend.controller;

import org.slf4j.Logger;
import org.slf4j.LoggerFactory;
import org.springframework.messaging.handler.annotation.MessageMapping;
import org.springframework.messaging.handler.annotation.Payload;
import org.springframework.messaging.simp.SimpMessagingTemplate;
import org.springframework.stereotype.Controller;
import ru.ctflab.chatbackend.dto.*;
import ru.ctflab.chatbackend.dto.request.ReadMessageRequest;
import ru.ctflab.chatbackend.dto.request.SendMessageRequest;
import ru.ctflab.chatbackend.dto.request.TypingRequest;
import ru.ctflab.chatbackend.service.ChatService;
import java.security.Principal;
import java.util.List;

@Controller
public class ChatWsController {

	private final ChatService chatService;
	private final SimpMessagingTemplate messagingTemplate;
	private static final Logger log = LoggerFactory.getLogger(ChatWsController.class);

	public ChatWsController(ChatService chatService, SimpMessagingTemplate messagingTemplate) {
		this.chatService = chatService;
		this.messagingTemplate = messagingTemplate;
	}

	@MessageMapping("/chat.send")
	public void handleSendMessage(@Payload SendMessageRequest request, Principal principal) {
		String senderUid = principal.getName();
		log.info("WS /chat.send - sender: {}, chatId: {}, clientMsgId: {}",
				senderUid, request.chatId(), request.clientMessageId());

		MessageDto savedMessage = chatService.saveMessage(
				request.chatId(),
				senderUid,
				request.content(),
				request.clientMessageId()
		);

		List<String> members = chatService.getChatMemberUsernames(request.chatId());
		for (String memberUid : members) {
			messagingTemplate.convertAndSendToUser(memberUid, "/queue/messages", savedMessage);
		}
		log.debug("WS /chat.send - delivered msgId: {} to {} members in chatId: {}",
				savedMessage.id(), members.size(), request.chatId());
	}

	@MessageMapping("/chat.read")
	public void handleReadMessage(@Payload ReadMessageRequest request, Principal principal) {
		String readerUid = principal.getName();
		log.debug("WS /chat.read - reader: {}, chatId: {}, lastReadMsgId: {}",
				readerUid, request.chatId(), request.lastReadMessageId());

		chatService.markAsRead(request.chatId(), readerUid, request.lastReadMessageId());

		ChatEventDto event = new ChatEventDto("MESSAGES_READ", request.chatId(), readerUid, request.lastReadMessageId());
		List<String> members = chatService.getChatMemberUsernames(request.chatId());
		for (String memberUid : members) {
			if (!memberUid.equals(readerUid)) {
				messagingTemplate.convertAndSendToUser(memberUid, "/queue/events", event);
			}
		}
	}

	@MessageMapping("/chat.typing")
	public void handleTyping(@Payload TypingRequest request, Principal principal) {
		String typerUid = principal.getName();
		log.trace("WS /chat.typing - user: {}, chatId: {}, isTyping: {}",
				typerUid, request.chatId(), request.isTyping());

		ChatEventDto event = new ChatEventDto(
				request.isTyping() ? "TYPING_START" : "TYPING_STOP",
				request.chatId(),
				typerUid,
				null
		);
		messagingTemplate.convertAndSend("/topic/chat." + request.chatId() + ".typing", event);
	}
}
