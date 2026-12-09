package ru.ctflab.chatbackend.repository;

import jakarta.persistence.EntityManager;
import jakarta.persistence.PersistenceContext;
import org.springframework.stereotype.Repository;
import ru.ctflab.chatbackend.model.UserEntity;

import java.util.List;
import java.util.Optional;

@Repository
public class UserRepository {

	@PersistenceContext
	private EntityManager em;

	public Optional<UserEntity> findByUsername(String username) {
		return Optional.ofNullable(em.find(UserEntity.class, username));
	}

	public UserEntity save(UserEntity user) {
		return em.merge(user);
	}

	public List<UserEntity> searchByQuery(String query) {
		String pattern = "%" + query.toLowerCase() + "%";
		return em.createQuery(
						"SELECT u FROM UserEntity u " +
								"WHERE LOWER(u.username) LIKE :pattern OR LOWER(u.displayName) LIKE :pattern " +
								"ORDER BY u.displayName ASC", UserEntity.class)
				.setParameter("pattern", pattern)
				.setMaxResults(20)
				.getResultList();
	}

	public List<String> findAllUsernames() {
		return em.createQuery(
						"SELECT u.username FROM UserEntity u ORDER BY u.username ASC",
						String.class)
				.getResultList();
	}


}
