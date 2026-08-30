import { heroui } from "@heroui/theme/plugin";

// Courier admin theme, aligned with the antd-look admin consoles: light-only,
// warm neutral surfaces (#fafafa canvas / #fff panels / #e4dfe1 strokes), antd
// default blue #1677ff as the primary action color, Inter, 4px control radius.
const antdBlue = {
  50: "#E6F4FF",
  100: "#BAE0FF",
  200: "#91CAFF",
  300: "#69B1FF",
  400: "#4096FF",
  500: "#1677FF",
  600: "#0958D9",
  700: "#003EB3",
  800: "#002C8C",
  900: "#001D66",
};

const antdGreen = {
  50: "#F6FFED",
  100: "#D9F7BE",
  200: "#B7EB8F",
  300: "#95DE64",
  400: "#73D13D",
  500: "#52C41A",
  600: "#389E0D",
  700: "#237804",
  800: "#135200",
  900: "#092B00",
};

const antdGold = {
  50: "#FFFBE6",
  100: "#FFF1B8",
  200: "#FFE58F",
  300: "#FFD666",
  400: "#FFC53D",
  500: "#FAAD14",
  600: "#D48806",
  700: "#AD6800",
  800: "#874D00",
  900: "#613400",
};

const courierRed = {
  50: "#FFF1F1",
  100: "#FFE3E3",
  200: "#FFC9CE",
  300: "#FFA3AD",
  400: "#FF6E84",
  500: "#F4557A",
  600: "#D93254",
  700: "#B8203F",
  800: "#AD132F",
  900: "#8C0F26",
};

export default heroui({
  themes: {
    light: {
      layout: {
        radius: {
          small: "4px",
          medium: "4px",
          large: "8px",
        },
        disabledOpacity: "0.45",
      },
      colors: {
        background: "#FAFAFA",
        foreground: "#101010",
        content1: "#FFFFFF",
        content2: "#F6F4F5",
        content3: "#EAE8E9",
        content4: "#E4DFE1",
        focus: "#1677FF",
        divider: "#E4DFE1",
        default: {
          50: "#FAFAFA",
          100: "#F0F0F0",
          200: "#E4DFE1",
          300: "#D2CCCE",
          400: "#BBBBBB",
          500: "#919191",
          600: "#666666",
          700: "#4B4B4B",
          800: "#2B2B2B",
          900: "#101010",
          DEFAULT: "#EAE8E9",
          foreground: "#101010",
        },
        primary: {
          ...antdBlue,
          DEFAULT: "#1677FF",
          foreground: "#FFFFFF",
        },
        secondary: {
          ...antdBlue,
          DEFAULT: "#4096FF",
          foreground: "#FFFFFF",
        },
        success: {
          ...antdGreen,
          DEFAULT: "#52C41A",
          foreground: "#FFFFFF",
        },
        warning: {
          ...antdGold,
          DEFAULT: "#FAAD14",
          foreground: "#101010",
        },
        danger: {
          ...courierRed,
          DEFAULT: "#F46",
          foreground: "#FFFFFF",
        },
      },
    },
  },
});
