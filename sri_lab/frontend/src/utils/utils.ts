export const formatDateTime = (iso: string) => {
  const date = new Date(iso);

  const day = date.toLocaleDateString("en-US", { day: "numeric" });
  const month = date.toLocaleDateString("en-US", { month: "short" });
  const time = date.toLocaleTimeString("en-US", {
    hour: "2-digit",
    minute: "2-digit",
  });

  return `${day} ${month}, ${time}`;
};

export const formatTime = (dateStr: string): string => {
  const date = new Date(dateStr);
  if (isNaN(date.getTime())) return "—";

  const hours = String(date.getHours()).padStart(2, "0");
  const minutes = String(date.getMinutes()).padStart(2, "0");

  return `${hours}:${minutes}`;
};

export const formatDate = (iso: string) => {
  const date = new Date(iso);

  const day = date.toLocaleDateString("en-US", { day: "numeric" });
  const month = date.toLocaleDateString("en-US", { month: "short" });

  return `${day} ${month.replace(".", "")}`;
};

const MONTHS_RU = [
  "January",
  "February",
  "March",
  "April",
  "May",
  "June",
  "July",
  "August",
  "September",
  "October",
  "November",
  "December",
];

const DAYS_RU = ["Sun", "Mon", "Tue", "Wed", "Thu", "Fri", "Sat"];

const MONTHS_RU_SHORT = [
  "of January",
  "of February",
  "of March",
  "of April",
  "of May",
  "of June",
  "of July",
  "of August",
  "of September",
  "of October",
  "of November",
  "of December",
];

const DAYS_RU_FULL = [
  "Sunday",
  "Monday",
  "Tuesday",
  "Wednesday",
  "Thursday",
  "Friday",
  "Saturday",
];

const formatTimeNot = (d: Date): string => {
  const h = String(d.getHours()).padStart(2, "0");
  const m = String(d.getMinutes()).padStart(2, "0");
  return `${h}:${m}`;
};

type DateRange = { start: Date; end: Date };

const parseRange = (rangeStr: string): DateRange | null => {
  const parts = rangeStr.split("—").map((s) => s.trim());
  if (parts.length !== 2) return null;

  const parseOne = (s: string): Date | null => {
    const cleaned = s.replace(/\s*UTC\s*$/, "").trim();
    const d = new Date(cleaned + " UTC");
    return isNaN(d.getTime()) ? null : d;
  };

  const start = parseOne(parts[0]);
  const end = parseOne(parts[1]);
  if (!start || !end) return null;

  return { start, end };
};

export const formatRange = (rangeStr: string): string => {
  const range = parseRange(rangeStr);
  if (!range) return "—";

  const { start, end } = range;

  const day = start.getDate();
  const month = MONTHS_RU[start.getMonth()];
  const weekday = DAYS_RU[start.getDay()];

  const timeStart = formatTimeNot(start);
  const timeEnd = formatTimeNot(end);

  return `${weekday}, ${day} ${month}, ${timeStart}–${timeEnd}`;
};

export const formatWeekdayDayMonth = (input: string | Date): string => {
  const d = typeof input === "string" ? new Date(input) : input;
  if (isNaN(d.getTime())) return "—";

  return `${DAYS_RU_FULL[d.getDay()]}, ${d.getDate()} ${MONTHS_RU_SHORT[d.getMonth()]}`;
};
