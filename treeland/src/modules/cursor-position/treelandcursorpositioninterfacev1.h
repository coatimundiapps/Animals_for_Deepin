// Copyright (C) 2026 UnionTech Software Technology Co., Ltd.
// SPDX-License-Identifier: Apache-2.0 OR LGPL-3.0-only OR GPL-2.0-only OR GPL-3.0-only

#pragma once

#include <wserver.h>

#include <QMetaObject>
#include <QObject>
#include <QPointF>
#include <QPointer>

#include <memory>

WAYLIB_SERVER_USE_NAMESPACE

class WCursor;
class TreelandCursorPositionInterfaceV1Private;

// Global treeland_cursor_position_v1: broadcasts the compositor pointer
// position and pointer button state to click-through overlay clients.
class TreelandCursorPositionInterfaceV1 : public QObject, public WServerInterface
{
    Q_OBJECT
public:
    explicit TreelandCursorPositionInterfaceV1(QObject *parent = nullptr);
    ~TreelandCursorPositionInterfaceV1() override;

    QByteArrayView interfaceName() const override;

    static constexpr int InterfaceVersion = 1;

    // Watches this cursor. Pass nullptr to stop watching.
    void setCursor(WCursor *cursor);

    void sendCurrent(wl_resource *resource) const;
    void sendPositionTo(wl_resource *resource, const QPointF &pos) const;
    void sendButtonsTo(wl_resource *resource, uint32_t mask) const;

private:
    void updatePosition(WCursor *cursor);
    void updateButtons(WCursor *cursor);

    QPointF m_position;
    uint32_t m_buttons = 0;
    QMetaObject::Connection m_cursorConnection;
    QMetaObject::Connection m_buttonsConnection;
    std::unique_ptr<TreelandCursorPositionInterfaceV1Private> d;
};
