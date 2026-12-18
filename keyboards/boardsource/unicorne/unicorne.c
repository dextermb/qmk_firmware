// Copyright 2024 jack (@waffle87)
// SPDX-License-Identifier: GPL-2.0-or-later
#include "quantum.h"
#include "greatsword.h"
#include "panels.h"

#ifdef OLED_ENABLE

#ifndef OLED_TIMEOUT
    #define OLED_TIMEOUT 60000
#endif

oled_rotation_t oled_init_kb(oled_rotation_t rotation) {
  return rotation;
}

bool oled_task_kb(void) {
  if (!oled_task_user()) {
    return false;
  }

  if (is_keyboard_master()) {
    greatsword_render();
  } else {
    panels_render();
  }

  return false;
}
#endif
