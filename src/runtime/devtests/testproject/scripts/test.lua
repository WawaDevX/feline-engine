-- Movement with Input
while true do
    if Input.KeyDown("D") then
        Transform.Set("Player", "x", Transform.Get("Player", "x") + 1)
    end
    if Input.KeyDown("A") then
        Transform.Set("Player", "x", Transform.Get("Player", "x") - 1)
    end
    if Input.KeyDown("W") then
        Transform.Set("Player", "y", Transform.Get("Player", "y") + 1)
    end
    if Input.KeyDown("S") then
        Transform.Set("Player", "y", Transform.Get("Player", "y") - 1)
    end

    -- Math utilities
    local clamped = Math.Clamp(Transform.Get("Player", "x"), -200, 200)
    Transform.Set("Player", "x", clamped)

    -- Debug logging
    if Input.KeyDown("SPACE") then
        Debug.Log("Player position: " .. Transform.Get("Player", "x") .. ", " .. Transform.Get("Player", "y"))
    end

    Camera.Follow("Player")

    Wait(1)
end