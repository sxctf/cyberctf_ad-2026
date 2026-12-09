package ru.ctflab.repository;

import org.springframework.data.repository.CrudRepository;
import org.springframework.stereotype.Repository;
import ru.ctflab.model.UserIdentity;

@Repository
public interface UserIdentityRepository extends CrudRepository<UserIdentity, String> {
}
