package ru.ctflab.chatbackend.service;

import org.slf4j.Logger;
import org.slf4j.LoggerFactory;
import org.springframework.http.HttpStatus;
import org.springframework.stereotype.Service;
import org.springframework.transaction.annotation.Transactional;
import org.springframework.web.server.ResponseStatusException;
import ru.ctflab.chatbackend.dto.*;
import ru.ctflab.chatbackend.model.*;
import ru.ctflab.chatbackend.repository.ChatRepository;
import ru.ctflab.chatbackend.repository.MessageRepository;
import ru.ctflab.chatbackend.repository.UserRepository;

import java.util.Collections;
import java.util.List;

@Service
public class ChatService {

	private static final Logger log = LoggerFactory.getLogger(ChatService.class);

	private final ChatRepository chatRepository;
	private final UserRepository userRepository;
	private final MessageRepository messageRepository;

	public ChatService(ChatRepository chatRepository, UserRepository userRepository, MessageRepository messageRepository) {
		this.chatRepository = chatRepository;
		this.userRepository = userRepository;
		this.messageRepository = messageRepository;
	}

	@Transactional
	public List<ChatDto> getUserChats(String username) {
		ChatDto favoritesChat = getOrCreatePrivateChat(username, username);

		List<ChatDto> otherChats = chatRepository.findAllByUsername(username).stream()
				.filter(chat -> !chat.getId().equals(favoritesChat.id()))
				.map(chat -> mapToChatDto(chat, username))
				.toList();

		List<ChatDto> result = new java.util.ArrayList<>();
		result.add(favoritesChat);
		result.addAll(otherChats);
		return result;
	}

	@Transactional
	public ChatDto getOrCreatePrivateChat(String currentUsername, String recipientUsername) {
		boolean isSelfChat = currentUsername.equals(recipientUsername);
		UserEntity currentUser = getUserOrThrow(currentUsername);
		UserEntity recipient = isSelfChat ? currentUser : getUserOrThrow(recipientUsername);

		ChatEntity chat = chatRepository.findPrivateChatBetween(currentUsername, recipientUsername)
				.orElseGet(() -> {
					ChatEntity newChat = new ChatEntity(ChatType.PRIVATE, null);
					newChat.addMember(currentUser, false);
					if (!isSelfChat) {
						newChat.addMember(recipient, false);
					}
					ChatEntity saved = chatRepository.save(newChat);
					if (!isSelfChat) {
						log.info("Created new private chat: chatId={}, users=[{}, {}]",
								saved.getId(), currentUsername, recipientUsername);
					} else {
						log.debug("Initialized favorites chat: chatId={}, user={}", saved.getId(), currentUsername);
					}
					return saved;
				});

		return mapToChatDto(chat, currentUsername);
	}

	@Transactional
	public ChatDto createGroupChat(String creatorUsername, String title, List<String> memberUsernames) {
		UserEntity creator = getUserOrThrow(creatorUsername);
		ChatEntity chat = new ChatEntity(ChatType.GROUP, title);
		chat.addMember(creator, true);

		int addedCount = 1;
		for (String memberUid : memberUsernames) {
			if (!memberUid.equals(creatorUsername)) {
				var userOpt = userRepository.findByUsername(memberUid);
				if (userOpt.isPresent()) {
					chat.addMember(userOpt.get(), false);
					addedCount++;
				} else {
					log.warn("Skipped unknown user '{}' while creating group chat '{}' by '{}'",
							memberUid, title, creatorUsername);
				}
			}
		}

		ChatEntity saved = chatRepository.save(chat);
		log.info("Created group chat: chatId={}, title='{}', creator={}, totalMembers={}",
				saved.getId(), title, creatorUsername, addedCount);
		return mapToChatDto(saved, creatorUsername);
	}

	@Transactional(readOnly = true)
	public List<MessageDto> getChatHistory(Long chatId, String username, int page, int size) {
		verifyMembership(chatId, username);
		List<MessageEntity> messages = messageRepository.findHistory(chatId, page, size);
		Collections.reverse(messages);
		return messages.stream()
				.map(this::mapToMessageDto)
				.toList();
	}

	@Transactional
	public MessageDto saveMessage(Long chatId, String senderUsername, String content, String clientMessageId) {
		ChatMemberEntity member = verifyMembership(chatId, senderUsername);
		MessageEntity saved = messageRepository.save(
				new MessageEntity(member.getChat(), member.getUser(), content, clientMessageId)
		);
		member.setLastReadMessageId(saved.getId());
		log.debug("Saved message: msgId={}, clientMsgId={}, chatId={}, sender={}",
				saved.getId(), clientMessageId, chatId, senderUsername);
		return mapToMessageDto(saved);
	}

	@Transactional
	public void markAsRead(Long chatId, String username, Long lastReadMessageId) {
		ChatMemberEntity member = verifyMembership(chatId, username);
		if (lastReadMessageId > member.getLastReadMessageId()) {
			member.setLastReadMessageId(lastReadMessageId);
			log.debug("Updated read pointer: chatId={}, user={}, lastReadMsgId={}",
					chatId, username, lastReadMessageId);
		}
	}

	@Transactional(readOnly = true)
	public List<String> getChatMemberUsernames(Long chatId) {
		ChatEntity chat = chatRepository.findById(chatId)
				.orElseThrow(() -> {
					log.warn("Requested members for non-existent chatId={}", chatId);
					return new ResponseStatusException(HttpStatus.NOT_FOUND, "Чат не найден");
				});
		return chat.getMembers().stream()
				.map(m -> m.getUser().getUsername())
				.toList();
	}

	private ChatMemberEntity verifyMembership(Long chatId, String username) {
		return chatRepository.findMember(chatId, username)
				.orElseThrow(() -> {
					log.warn("Access denied: user '{}' is not a member of chatId={}", username, chatId);
					return new ResponseStatusException(HttpStatus.FORBIDDEN, "Нет доступа к чату");
				});
	}

	private UserEntity getUserOrThrow(String username) {
		return userRepository.findByUsername(username)
				.orElseThrow(() -> {
					log.warn("User not found in database: username='{}'", username);
					return new ResponseStatusException(HttpStatus.NOT_FOUND, "Пользователь не найден: " + username);
				});
	}

	private ChatDto mapToChatDto(ChatEntity chat, String currentUsername) {
		List<UserDto> members = chat.getMembers().stream()
				.map(m -> new UserDto(m.getUser().getUsername(), m.getUser().getDisplayName(), m.getUser().getLastSeenAt()))
				.toList();

		String title = chat.getTitle();
		if (chat.getType() == ChatType.PRIVATE) {
			title = members.stream()
					.filter(u -> !u.username().equals(currentUsername))
					.map(UserDto::displayName)
					.findFirst()
					.orElse("Избранное");
		}

		MessageDto lastMsg = messageRepository.findLastMessage(chat.getId())
				.map(this::mapToMessageDto)
				.orElse(null);

		Long lastReadId = chat.getMembers().stream()
				.filter(m -> m.getUser().getUsername().equals(currentUsername))
				.map(ChatMemberEntity::getLastReadMessageId)
				.findFirst()
				.orElse(0L);

		long unreadCount = messageRepository.countUnread(chat.getId(), lastReadId, currentUsername);

		return new ChatDto(chat.getId(), chat.getType(), title, members, lastMsg, unreadCount);
	}

	private MessageDto mapToMessageDto(MessageEntity m) {
		return new MessageDto(
				m.getId(),
				m.getChat().getId(),
				m.getSender().getUsername(),
				m.getSender().getDisplayName(),
				m.getContent(),
				m.getSentAt(),
				m.getClientMessageId()
		);
	}
}
