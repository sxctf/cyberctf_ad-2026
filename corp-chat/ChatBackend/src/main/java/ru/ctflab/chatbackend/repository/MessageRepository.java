package ru.ctflab.chatbackend.repository;

import jakarta.persistence.EntityManager;
import jakarta.persistence.PersistenceContext;
import org.springframework.stereotype.Repository;
import ru.ctflab.chatbackend.model.MessageEntity;

import java.util.List;
import java.util.Optional;

@Repository
public class MessageRepository {

	@PersistenceContext
	private EntityManager em;

	public MessageEntity save(MessageEntity message) {
		em.persist(message);
		return message;
	}

	public List<MessageEntity> findHistory(Long chatId, int page, int size) {
		return em.createQuery(
						"SELECT m FROM MessageEntity m " +
								"WHERE m.chat.id = :chatId " +
								"ORDER BY m.id DESC", MessageEntity.class)
				.setParameter("chatId", chatId)
				.setFirstResult(page * size)
				.setMaxResults(size)
				.getResultList();
	}

	public Optional<MessageEntity> findLastMessage(Long chatId) {
		List<MessageEntity> result = em.createQuery(
						"SELECT m FROM MessageEntity m " +
								"WHERE m.chat.id = :chatId " +
								"ORDER BY m.id DESC", MessageEntity.class)
				.setParameter("chatId", chatId)
				.setMaxResults(1)
				.getResultList();
		return result.stream().findFirst();
	}

	public long countUnread(Long chatId, Long lastReadMessageId, String currentUsername) {
		return em.createQuery(
						"SELECT COUNT(m) FROM MessageEntity m " +
								"WHERE m.chat.id = :chatId " +
								"AND m.id > :lastReadId " +
								"AND m.sender.username <> :username", Long.class)
				.setParameter("chatId", chatId)
				.setParameter("lastReadId", lastReadMessageId == null ? 0L : lastReadMessageId)
				.setParameter("username", currentUsername)
				.getSingleResult();
	}
}
