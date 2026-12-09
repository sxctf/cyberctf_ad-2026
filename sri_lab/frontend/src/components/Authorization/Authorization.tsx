import styles from "./Authorization.module.css";
import { useState } from "react";
import { useLogin, useRegister } from "@features/auth/mutations";
import LabelInput from "@components/SharedComponents/LabelInput";
import RedButton from "@components/SharedComponents/RedButton";
import SRILogo from "@components/SharedComponents/SRILogo";

type AuthMode = "authorization" | "registration";

const Authorization = () => {
  const login = useLogin();
  const register = useRegister();

  const [username, setUsername] = useState<string>("");
  const [displayName, setDisplayName] = useState<string>("");
  const [password, setPassword] = useState<string>("");
  const [formMode, setFormMode] = useState<AuthMode>("authorization");

  const mutation = formMode === "authorization" ? login : register;

  const handleSubmit = () => {
    if (formMode === "authorization") {
      login.mutate({ username, password });
    } else {
      register.mutate({ username, displayName, password });
    }
  };

  return (
    <div className={styles.authContainer}>
      <section className={styles.leftSection}>
        <div className={styles.leftSectionContainer}>
          <div className={styles.leftSectionHeader}>
            <span className={styles.leftSectionHeaderLogo}>SRLab</span>
            <SRILogo />
          </div>

          <div className={styles.leftSectionDescription}>
            <h1 className={styles.leftSectionDescriptionTitle}>
              Laboratory booking and experiment tracking
            </h1>
            <p className={styles.leftSectionDescriptionText}>
              Laboratory schedules, bookings, experiment logs, and notifications
              for institute staff.
            </p>
          </div>

          <div className={styles.leftSectionFooter}></div>
        </div>
      </section>
      <section className={styles.rightSection}>
        <div className={styles.rightSectionMode}>
          <span
            className={`${styles.signInText} ${formMode === "authorization" ? styles.signInTextActive : ""}`}
            onClick={() => setFormMode("authorization")}
          >
            Sign in
          </span>
          <span
            className={`${styles.signInText} ${formMode === "registration" ? styles.signInTextActive : ""}`}
            onClick={() => setFormMode("registration")}
          >
            Sign up
          </span>
        </div>
        <h2 className={styles.rightSectionHeader}>
          {formMode === "authorization" ? "Login portal" : "New account"}
        </h2>
        <div className={styles.rightSectionForm}>
          <LabelInput
            upperText="User Name"
            value={username}
            setValue={setUsername}
          />
          {formMode === "registration" && (
            <LabelInput
              upperText="Display name"
              value={displayName}
              setValue={setDisplayName}
            />
          )}
          <LabelInput
            upperText="Password"
            type="password"
            value={password}
            setValue={setPassword}
          />
          <RedButton
            buttonText={`${formMode === "authorization" ? "Sign in" : "Sign up"}`}
            onClickFunction={handleSubmit}
            isLoading={mutation.isPending}
          />
        </div>
      </section>
    </div>
  );
};

export default Authorization;
