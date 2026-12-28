find_package(TreelandProtocols REQUIRED)

waylib_generate_qtwayland_server_protocol(libtreeland
    PROTOCOL ${CMAKE_CURRENT_SOURCE_DIR}/treeland-cursor-position-unstable-v1.xml
    BASENAME treeland-cursor-position-unstable-v1
)

impl_treeland(
    NAME
        module_cursor_position
    SOURCE
        ${CMAKE_SOURCE_DIR}/src/modules/cursor-position/treelandcursorpositioninterfacev1.h
        ${CMAKE_SOURCE_DIR}/src/modules/cursor-position/treelandcursorpositioninterfacev1.cpp
)
