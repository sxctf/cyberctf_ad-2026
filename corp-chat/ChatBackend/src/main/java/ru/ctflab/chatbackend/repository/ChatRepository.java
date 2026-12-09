package ru.ctflab.chatbackend.repository;

import jakarta.persistence.EntityManager;
import jakarta.persistence.PersistenceContext;
import org.springframework.stereotype.Repository;
import ru.ctflab.chatbackend.model.ChatEntity;
import ru.ctflab.chatbackend.model.ChatMemberEntity;
import ru.ctflab.chatbackend.model.ChatType;

import java.util.List;
import java.util.Optional;

@Repository
public class ChatRepository {

	@PersistenceContext
	private EntityManager em;

	public ChatEntity save(ChatEntity chat) {
		if (chat.getId() == null) {
			em.persist(chat);
			return chat;
		}
		return em.merge(chat);
	}

	public Optional<ChatEntity> findById(Long id) {
		return Optional.ofNullable(em.find(ChatEntity.class, id));
	}

	public Optional<ChatEntity> findPrivateChatBetween(String user1, String user2) {
		if (user1.equals(user2)) {
			return findSelfChat(user1);
		}
		List<ChatEntity> result = em.createQuery(
						"SELECT c FROM ChatEntity c " +
								"JOIN c.members m1 ON m1.user.username = :u1 " +
								"JOIN c.members m2 ON m2.user.username = :u2 " +
								"WHERE c.type = :type AND SIZE(c.members) = 2", ChatEntity.class)
				.setParameter("u1", user1)
				.setParameter("u2", user2)
				.setParameter("type", ChatType.PRIVATE)
				.getResultList();
		return result.stream().findFirst();
	}

	private Optional<ChatEntity> findSelfChat(String username) {
		List<ChatEntity> result = em.createQuery(
						"SELECT c FROM ChatEntity c " +
								"JOIN c.members m ON m.user.username = :u " +
								"WHERE c.type = :type AND SIZE(c.members) = 1", ChatEntity.class)
				.setParameter("u", username)
				.setParameter("type", ChatType.PRIVATE)
				.getResultList();
		return result.stream().findFirst();
	}

	public List<ChatEntity> findAllByUsername(String username) {
		return em.createQuery(
						"SELECT DISTINCT c FROM ChatEntity c " +
								"JOIN FETCH c.members m " +
								"WHERE c.id IN (SELECT cm.chat.id FROM ChatMemberEntity cm WHERE cm.user.username = :username)",
						ChatEntity.class)
				.setParameter("username", username)
				.getResultList();
	}

	public Optional<ChatMemberEntity> findMember(Long chatId, String username) {
		List<ChatMemberEntity> result = em.createQuery(
						"SELECT cm FROM ChatMemberEntity cm " +
								"WHERE cm.chat.id = :chatId AND cm.user.username = :username", ChatMemberEntity.class)
				.setParameter("chatId", chatId)
				.setParameter("username", username)
				.getResultList();
		return result.stream().findFirst();
	}
}
