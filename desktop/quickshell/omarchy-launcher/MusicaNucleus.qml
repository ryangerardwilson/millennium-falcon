pragma ComponentBehavior: Bound
import QtQuick
import QtQuick.Shapes

// MusicaNucleus is the Musica picture's glass circle at rest: the dark body,
// the cool rim, the warm core, and the glow behind it. It breathes as that
// circle breathes when nothing is striking. It does not draw the shells or
// the electrons, and it does not grow.
Item {
    id: nucleus

    property real nucleusRadius: 40
    readonly property color warm: Qt.rgba(1, 0.955, 0.9, 1)
    readonly property color cool: Qt.rgba(0.87, 0.925, 1, 1)
    property real breath: 0

    width: nucleus.nucleusRadius * 1.98
    height: width

    SequentialAnimation on breath {
        loops: Animation.Infinite
        running: nucleus.visible

        NumberAnimation {
            from: 0
            to: 1
            duration: 2600
            easing.type: Easing.InOutSine
        }

        NumberAnimation {
            from: 1
            to: 0
            duration: 2600
            easing.type: Easing.InOutSine
        }

    }

    // The warm glow behind the circle, the same disc the picture draws when
    // the swell is at rest.
    Shape {
        x: nucleus.width / 2 - 100
        y: nucleus.height / 2 - 100
        z: -2
        width: 200
        height: 200
        scale: nucleus.nucleusRadius * 4.2 / 100
        opacity: Math.min(1, 0.32 + 0.08 * nucleus.breath)
        preferredRendererType: Shape.CurveRenderer

        ShapePath {
            strokeColor: "transparent"

            fillGradient: RadialGradient {
                centerX: 100
                centerY: 100
                centerRadius: 100
                focalX: 100
                focalY: 100

                GradientStop {
                    position: 0
                    color: Qt.rgba(nucleus.warm.r, nucleus.warm.g, nucleus.warm.b, 0.16)
                }

                GradientStop {
                    position: 0.3
                    color: Qt.rgba(nucleus.warm.r, nucleus.warm.g, nucleus.warm.b, 0.07)
                }

                GradientStop {
                    position: 0.65
                    color: Qt.rgba(nucleus.warm.r, nucleus.warm.g, nucleus.warm.b, 0.016)
                }

                GradientStop {
                    position: 1
                    color: Qt.rgba(nucleus.warm.r, nucleus.warm.g, nucleus.warm.b, 0)
                }

            }

            PathAngleArc {
                centerX: 100
                centerY: 100
                radiusX: 100
                radiusY: 100
                startAngle: 0
                sweepAngle: 360
            }

        }

    }

    // The glass body. The picture draws this same 200px art at
    // nucleusRadius / 100, with the rim on a path of radius 99.
    Item {
        x: nucleus.width / 2 - 100
        y: nucleus.height / 2 - 100
        width: 200
        height: 200
        scale: nucleus.nucleusRadius / 100

        Shape {
            anchors.fill: parent
            preferredRendererType: Shape.CurveRenderer

            ShapePath {
                strokeColor: "transparent"

                fillGradient: RadialGradient {
                    centerX: 100
                    centerY: 100
                    centerRadius: 150
                    focalX: 100
                    focalY: 100

                    GradientStop {
                        position: 0.62
                        color: Qt.rgba(nucleus.cool.r, nucleus.cool.g, nucleus.cool.b, 0.12)
                    }

                    GradientStop {
                        position: 0.78
                        color: Qt.rgba(nucleus.cool.r, nucleus.cool.g, nucleus.cool.b, 0.035)
                    }

                    GradientStop {
                        position: 1
                        color: Qt.rgba(nucleus.cool.r, nucleus.cool.g, nucleus.cool.b, 0)
                    }

                }

                PathAngleArc {
                    centerX: 100
                    centerY: 100
                    radiusX: 150
                    radiusY: 150
                    startAngle: 0
                    sweepAngle: 360
                }

            }

            ShapePath {
                strokeColor: Qt.rgba(nucleus.cool.r, nucleus.cool.g, nucleus.cool.b, 0.55)
                strokeWidth: 2
                fillColor: Qt.rgba(0.012, 0.012, 0.016, 0.92)

                PathAngleArc {
                    centerX: 100
                    centerY: 100
                    radiusX: 99
                    radiusY: 99
                    startAngle: 0
                    sweepAngle: 360
                }

            }

        }

        Shape {
            anchors.fill: parent
            opacity: Math.min(1, 0.16 + 0.06 * nucleus.breath)
            preferredRendererType: Shape.CurveRenderer

            ShapePath {
                strokeColor: "transparent"

                fillGradient: RadialGradient {
                    centerX: 100
                    centerY: 108
                    centerRadius: 100
                    focalX: 100
                    focalY: 108

                    GradientStop {
                        position: 0
                        color: Qt.rgba(nucleus.warm.r, nucleus.warm.g, nucleus.warm.b, 0.55)
                    }

                    GradientStop {
                        position: 0.45
                        color: Qt.rgba(nucleus.warm.r, nucleus.warm.g, nucleus.warm.b, 0.22)
                    }

                    GradientStop {
                        position: 0.85
                        color: Qt.rgba(nucleus.warm.r, nucleus.warm.g, nucleus.warm.b, 0.05)
                    }

                    GradientStop {
                        position: 1
                        color: Qt.rgba(nucleus.warm.r, nucleus.warm.g, nucleus.warm.b, 0)
                    }

                }

                PathAngleArc {
                    centerX: 100
                    centerY: 100
                    radiusX: 99
                    radiusY: 99
                    startAngle: 0
                    sweepAngle: 360
                }

            }

        }

    }

}
