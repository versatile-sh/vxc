/** A small gopher drawn for the site in the spirit of the Go gopher, which Renée French designed (CC BY 4.0); the outline takes the colour of its text. */
export function Gopher() {
  return (
    <svg viewBox="0 0 32 32" width="1em" height="1em" fill="none" stroke="currentColor" strokeWidth="1.4" strokeLinejoin="round" aria-hidden="true" focusable="false">
      <circle cx="7.5" cy="8.5" r="3.2" fill="#6ad7e5" />
      <circle cx="24.5" cy="8.5" r="3.2" fill="#6ad7e5" />
      <path d="M16 6c6.6 0 11 4.6 11 11.4 0 5.6-3.4 9.6-11 9.6S5 23 5 17.4C5 10.6 9.4 6 16 6Z" fill="#6ad7e5" />
      <circle cx="11.2" cy="14.6" r="4" fill="#ffffff" />
      <circle cx="20.8" cy="14.6" r="4" fill="#ffffff" />
      <circle cx="12" cy="15.2" r="1.5" fill="currentColor" stroke="none" />
      <circle cx="20" cy="15.2" r="1.5" fill="currentColor" stroke="none" />
      <ellipse cx="16" cy="20.6" rx="3" ry="2.1" fill="#8a5a3c" />
      <path d="M14.1 22.4h1.8v3.2h-1.8ZM16.1 22.4h1.8v3.2h-1.8Z" fill="#ffffff" strokeWidth="1" />
    </svg>
  );
}
