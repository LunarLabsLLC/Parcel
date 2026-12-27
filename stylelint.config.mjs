export default {
  rules: {
    "color-no-hex": true,
    "declaration-property-value-disallowed-list": {
      "/^(color|background(-color)?|border(-color)?)$/": ["/(rgba?|hsla?|oklch|lab)\\(/"],
      "/^border.*radius$/": ["/[0-9](px|rem|%)/"],
      "/^(transition|animation)(-duration)?$/": ["/[0-9]m?s/"],
      "box-shadow": ["/^(?!.*var\\(|none)/"],
      "z-index": ["/^[1-9]/"]
    }
  }
};
