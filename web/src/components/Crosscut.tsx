import crosscut from "../assets/crosscut.svg?no-inline";

export function Crosscut() {
  return (
    <svg viewBox="0 0 448 110" role="img" aria-label="Shicho" fill="currentColor">
      <use
        href={`${crosscut}#crosscut`}
        transform="translate(-4 -1) scale(7)"
        color="var(--accent)"
        fill="var(--text-primary)"
      />
      <g transform="translate(128 18) scale(.738)" fillRule="evenodd">
        <path transform="translate(0)" d="M66 1V31H62C59 15 49 4 34 4C23 4 15 10 15 18C15 28 23 31 42 38C61 45 71 53 71 69C71 89 54 102 32 102C21 102 10 99 3 94V66H7C11 85 20 96 35 96C47 96 55 90 55 80C55 71 47 67 30 61C11 54 2 46 2 30C2 11 17 -2 37 -2C48 -2 54 1 60 4L63 1Z" />
        <path transform="translate(74)" d="M1 2L28 -4H30V44C37 35 45 31 54 31C67 31 74 40 74 55V88C74 95 76 96 83 97V100H46V97C52 96 54 94 54 88V55C54 45 51 41 44 41C38 41 34 45 30 50V88C30 94 32 96 38 97V100H1V97C8 96 10 94 10 88V15C10 9 8 7 1 6Z" />
        <path transform="translate(161)" d="M1 38L28 31H30V88C30 94 32 96 39 97V100H1V97C8 96 10 94 10 88V50C10 44 8 43 1 42ZM7.8 9a11.2 11.2 0 1 1 22.4 0a11.2 11.2 0 1 1 -22.4 0Z" />
        <path transform="translate(202)" d="M64 81C59 95 47 102 34 102C14 102 1 88 1 68C1 46 17 31 38 31C54 31 64 38 64 48A9.6 9.6 0 1 1 44.8 48C44.8 44 46 36 37 36C27 36 21 48 21 62C21 80 29 91 41 91C50 91 56 87 61 79Z" />
        <path transform="translate(268)" d="M1 2L28 -4H30V44C37 35 45 31 54 31C67 31 74 40 74 55V88C74 95 76 96 83 97V100H46V97C52 96 54 94 54 88V55C54 45 51 41 44 41C38 41 34 45 30 50V88C30 94 32 96 38 97V100H1V97C8 96 10 94 10 88V15C10 9 8 7 1 6Z" />
        <path transform="translate(352)" d="M38 31C60 31 74 44 74 66C74 88 58 102 37 102C15 102 1 89 1 67C1 45 17 31 38 31ZM36 36C27 36 22 45 22 63C22 85 28 97 39 97C48 97 53 88 53 70C53 48 47 36 36 36Z" />
      </g>
    </svg>
  );
}
