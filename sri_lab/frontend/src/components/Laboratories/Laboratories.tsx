import { useState } from "react";
import styles from "./Laboratories.module.css";
import Calendar from "./Calendar/Calendar";
import { MoveUp, Bell } from "lucide-react";
import { useNavigate, useParams } from "react-router-dom";
import {
  useLabs,
  useLab,
  useLabSchedule,
} from "@features/laboratories/queries";
import { useCreateBooking } from "@features/bookings/mutation";
import { useSubscribe } from "@features/subscriptions/mutations";
import LabelInput from "@components/SharedComponents/LabelInput";
import RedButton from "@components/SharedComponents/RedButton";
import TransparentButton from "@components/SharedComponents/TransparentButton";
import HeaderText from "@components/SharedComponents/HeaderText";
import Loader from "@components/SharedComponents/Loader";
import ErrorMessage from "@components/SharedComponents/ErrorMessage";
import InfoMessage from "@components/SharedComponents/InfoMessage";

const Laboratories = () => {
  const navigate = useNavigate();
  const createBookingMutation = useCreateBooking();
  const subscribe = useSubscribe();

  const { labId } = useParams<{ labId: string }>();

  const {
    labs,
    isLoading: isLoadingLabs,
    isError: isErrorLabs,
    error: errorLabs,
  } = useLabs();
  const { lab } = useLab(labId);
  const { schedule } = useLabSchedule(labId);

  const [searchValue, setSearchValue] = useState<string>("");
  const [dateValue, setDateValue] = useState<string>("");
  const [beginning, setBeginning] = useState<string>("");
  const [end, setEnd] = useState<string>("");
  const [purposeText, setPurposeText] = useState<string>("");
  const [note, setNote] = useState<string>("");
  const [resetKey, setResetKey] = useState(0);

  const handleRangeChange = (
    range: { date: string; start: string; end: string } | null,
  ) => {
    if (!range) {
      setDateValue("");
      setBeginning("");
      setEnd("");
      return;
    }
    setDateValue(range.date);
    setBeginning(range.start);
    setEnd(range.end);
  };

  const filteredLabs = labs.filter((lab) => {
    const query = searchValue.trim().toLowerCase();
    if (!query) return true;

    const matchesName = lab.name.toLowerCase().includes(query);
    const matchesBuilding = lab.building.toLowerCase().includes(query);
    const matchesEquipment = lab.equipment.some((item) =>
      item.toLowerCase().includes(query),
    );

    return matchesName || matchesBuilding || matchesEquipment;
  });

  const handleCreateBooking = () => {
    if (!labId || !dateValue || !beginning || !end) return;

    const [endHours, endMinutes] = end.split(":").map(Number);
    const adjustedEnd = `${String(endHours - 1).padStart(2, "0")}:${String(endMinutes).padStart(2, "0")}`;

    createBookingMutation.mutate(
      {
        labId,
        startTime: new Date(`${dateValue}T${beginning}:00`).toISOString(),
        endTime: new Date(`${dateValue}T${adjustedEnd}:00`).toISOString(),
        purpose: purposeText,
        accessNote: note,
      },
      {
        onSuccess: () => resetBooking(),
      },
    );
  };

  const handleSubscription = (labId: string) => {
    const topic = "lab:" + labId;
    subscribe.mutate({ topic: topic });
  };

  const resetBooking = () => {
    setDateValue("");
    setBeginning("");
    setEnd("");
    setPurposeText("");
    setNote("");
    setResetKey((k) => k + 1);
  };

  if (labId) {
    if (!lab) {
      return <div>Laboratory not found</div>;
    }

    return (
      <div className={styles.oneLabContainer}>
        <nav className={styles.navigationBackContainer}>
          <button
            className={styles.backButton}
            onClick={() => navigate("/laboratories")}
          >
            {" "}
            <MoveUp className={styles.arrowBack} />
            All laboratories
          </button>
        </nav>
        <header className={styles.oneLabHeader}>
          <div className={styles.labDescription}>
            <p className={styles.labId}>{lab.id}</p>
            <h1 className={styles.labHeader}>{lab.name}</h1>
            <span className={styles.labBuilding}>
              {lab.building} · The lab fits {lab.capacity} people
            </span>
          </div>
          <TransparentButton
            buttonText="Subscribe for updates"
            onClickFunction={() => handleSubscription(labId)}
            icon={
              <Bell
                width={18}
                height={18}
                strokeWidth={1}
                color="var(--color-grey)"
              />
            }
          />
        </header>

        <section className={styles.subHeader}>
          <div className={styles.subHeaderLeftPart}>
            <p className={styles.leftPartDescription}>DESCRIPTION</p>
            <p className={styles.leftPartDescriptionText}>{lab.description}</p>
          </div>
          <div className={styles.subHeaderRightPart}>
            <p className={styles.leftPartDescription}>EQUIPMENT</p>
            <ul className={styles.leftPartOptions}>
              {lab.equipment.map((item) => (
                <li key={item} className={styles.leftPartDescriptionText}>
                  {item}
                </li>
              ))}
            </ul>
          </div>
        </section>
        <section className={styles.calendarInstruction}>
          <span className={styles.calendarInstructionItem}>
            <div
              className={[styles.calendarInstructionColor, styles.booked].join(
                " ",
              )}
            ></div>
            <span className={styles.calendarInstructionText}>Booked</span>
          </span>
          <span className={styles.calendarInstructionItem}>
            <div
              className={[
                styles.calendarInstructionColor,
                styles.yourBooking,
              ].join(" ")}
            ></div>
            <span className={styles.calendarInstructionText}>Your booking</span>
          </span>
          <span className={styles.calendarInstructionItem}>
            <div
              className={[
                styles.calendarInstructionColor,
                styles.choosenInterval,
              ].join(" ")}
            ></div>
            <span className={styles.calendarInstructionText}>
              Choosen interval
            </span>
          </span>
          <span className={styles.calendarInstructionItem}>
            <div
              className={[
                styles.calendarInstructionColor,
                styles.pastTime,
              ].join(" ")}
            ></div>
            <span className={styles.calendarInstructionText}>Past time</span>
          </span>
        </section>
        <section className={styles.calendarSection}>
          <div className={styles.calendarContainer}>
            <Calendar
              schedule={schedule}
              resetKey={resetKey}
              onRangeChange={handleRangeChange}
            />
          </div>
          <div className={styles.calendarFormContainer}>
            <header className={styles.formHeader}>New booking</header>
            <LabelInput
              upperText="Date"
              type="date"
              value={dateValue}
              setValue={setDateValue}
            />
            <div className={styles.periodPickingContainer}>
              <LabelInput
                upperText="Beginning"
                type="time"
                value={beginning}
                setValue={setBeginning}
              />
              <LabelInput
                upperText="End"
                type="time"
                value={end}
                setValue={setEnd}
              />
            </div>
            <button
              type="button"
              className={styles.resetButton}
              onClick={resetBooking}
            >
              Reset
            </button>
            <LabelInput
              upperText="Purpose"
              isTextarea={true}
              value={purposeText}
              setValue={setPurposeText}
            />
            <LabelInput upperText="Note" value={note} setValue={setNote} />
            <p className={styles.postText}>Only you and admin can see it</p>
            <RedButton
              buttonText="Book"
              onClickFunction={handleCreateBooking}
            />
          </div>
        </section>
      </div>
    );
  }

  return (
    <div className={styles.labContainer}>
      <section className={styles.labHeaderContainer}>
        <HeaderText
          text="Laboratories"
          subText="Catalog of rooms and equipment. Open a laboratory to view
            availability and make a reservation"
        />
        <LabelInput
          upperText="Search by name, building, or equipment"
          value={searchValue}
          setValue={setSearchValue}
        />
      </section>
      <span className={styles.labStatistic}>
        <p>All: {filteredLabs.length}</p>
        <p>The laboratory ID is used in subscription topics: lab:{"<id>"}</p>
      </span>
      <ul className={styles.labOptionsContainer}>
        {isLoadingLabs && <Loader size={32} />}
        {isErrorLabs && (
          <ErrorMessage
            text={`Failed to load laboratories: ${errorLabs?.message ?? "Unknown error"}`}
          />
        )}
        {filteredLabs.map((lab) => (
          <li
            key={lab.id}
            className={styles.labOption}
            onClick={() => navigate(`/laboratories/${lab.id}`)}
          >
            <>
              <p className={styles.labId}>{lab.id}</p>
              <h2 className={styles.labName}>{lab.name}</h2>
              <p className={styles.labAddress}>{lab.building}</p>
              <ul className={styles.labEquipmentList}>
                {lab.equipment.map((item) => (
                  <li key={item} className={styles.labItem}>
                    {item}
                  </li>
                ))}
              </ul>
            </>
            <div className={styles.scheduleButton}>
              <span className={styles.scheduleButtonText}>
                Schedule and booking
              </span>
              <MoveUp className={styles.buttonArrow} />
            </div>
          </li>
        ))}
      </ul>
      {filteredLabs.length === 0 && (
        <InfoMessage text="No laboratories match your search" />
      )}
    </div>
  );
};

export default Laboratories;
